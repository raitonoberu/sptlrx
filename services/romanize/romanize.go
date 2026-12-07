// Package romanize wraps a lyrics provider and rewrites lines written in
// non-Latin scripts into Latin letters (e.g. Hindi "तुम ही हो" -> "tum hi ho").
// It uses Google Translate's unofficial endpoint; on any failure the original
// lyrics are returned unchanged.
package romanize

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/raitonoberu/sptlrx/lyrics"
)

const endpoint = "https://translate.googleapis.com/translate_a/single"

type Provider struct {
	inner lyrics.Provider
	http  http.Client
}

func New(inner lyrics.Provider) *Provider {
	return &Provider{inner: inner, http: http.Client{Timeout: 10 * time.Second}}
}

// Lyrics implements lyrics.Provider.
func (p *Provider) Lyrics(artist, track string) ([]lyrics.Line, error) {
	lines, err := p.inner.Lyrics(artist, track)
	return p.apply(lines), err
}

// LyricsWithDuration implements lyrics.DurationProvider when the inner one does.
func (p *Provider) LyricsWithDuration(artist, track string, duration int) ([]lyrics.Line, error) {
	dp, ok := p.inner.(lyrics.DurationProvider)
	if !ok {
		return p.Lyrics(artist, track)
	}
	lines, err := dp.LyricsWithDuration(artist, track, duration)
	return p.apply(lines), err
}

// needsRomanizing reports whether s has letters outside the Latin script.
func needsRomanizing(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) {
			return true
		}
	}
	return false
}

func (p *Provider) apply(lines []lyrics.Line) []lyrics.Line {
	var idx []int
	var texts []string
	for i, l := range lines {
		if needsRomanizing(l.Words) {
			idx = append(idx, i)
			texts = append(texts, strings.ReplaceAll(l.Words, "\n", " "))
		}
	}
	if len(idx) == 0 {
		return lines
	}

	out := p.batch(texts)
	if out == nil {
		out = p.perLine(texts)
	}
	for k, i := range idx {
		if out[k] != "" {
			lines[i].Original = lines[i].Words
			lines[i].Words = out[k]
			lines[i].WordTimes = nil // word count changed; UI estimates instead
		}
	}
	return lines
}

// batch romanizes all lines in one request; nil if line count is not kept.
func (p *Provider) batch(texts []string) []string {
	res, err := p.request(strings.Join(texts, "\n"))
	if err != nil {
		return nil
	}
	parts := strings.Split(res, "\n")
	if len(parts) != len(texts) {
		return nil
	}
	return parts
}

// perLine romanizes each line separately (some scripts, like Japanese,
// lose line breaks in batch mode). Failed lines stay empty.
func (p *Provider) perLine(texts []string) []string {
	out := make([]string, len(texts))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, t := range texts {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if r, err := p.request(t); err == nil {
				out[i] = strings.TrimSpace(r)
			}
		}()
	}
	wg.Wait()
	return out
}

func (p *Provider) request(text string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	u := endpoint + "?" + url.Values{
		"client": {"gtx"}, "sl": {"auto"}, "tl": {"en"}, "dt": {"rm"}, "q": {text},
	}.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return "", err
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("romanize: status %d", resp.StatusCode)
	}

	// shape: [[[null,null,null,"romanized"]], ...]
	var data []json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || len(data) == 0 {
		return "", fmt.Errorf("romanize: bad response")
	}
	var sentences [][]any
	if err := json.Unmarshal(data[0], &sentences); err != nil {
		return "", fmt.Errorf("romanize: bad response")
	}
	var b strings.Builder
	for _, s := range sentences {
		if len(s) > 3 {
			if str, ok := s[3].(string); ok {
				b.WriteString(str)
			}
		}
	}
	if b.Len() == 0 {
		return "", fmt.Errorf("romanize: empty result")
	}
	return b.String(), nil
}

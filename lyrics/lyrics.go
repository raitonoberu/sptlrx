package lyrics

import (
	"strconv"
	"strings"
)

type Provider interface {
	Lyrics(artist, track string) ([]Line, error)
}

// DurationProvider can pick the version matching a track's duration (ms).
type DurationProvider interface {
	LyricsWithDuration(artist, track string, duration int) ([]Line, error)
}

type Line struct {
	Time  int    `json:"time"`
	Words string `json:"words"`
	// Original holds the line as written before romanization, if it was changed.
	Original string `json:"original,omitempty"`
	// WordTimes holds the start (ms) of each space-separated word in Words,
	// when the source had word timestamps (enhanced LRC). Nil otherwise.
	WordTimes []int `json:"wordTimes,omitempty"`
}

func Timesynced(lines []Line) bool {
	return len(lines) > 1 && lines[1].Time != 0
}

func IsTimestampLine(line string) bool {
	if len(line) < 10 {
		return false
	}
	return line[0] == '[' &&
		line[1] >= '0' && line[1] <= '9' &&
		line[2] >= '0' && line[2] <= '9' &&
		line[3] == ':' &&
		line[6] == '.' &&
		strings.IndexByte(line, ']') > 6
}

func ParseLrcLine(line string) Line {
	m, _ := strconv.Atoi(line[1:3])
	s, _ := strconv.Atoi(line[4:6])

	closeBracket := strings.IndexByte(line, ']')

	msStr := line[7:closeBracket]
	ms, _ := strconv.Atoi(msStr)
	if len(msStr) == 2 {
		ms *= 10
	} else if len(msStr) == 1 {
		ms *= 100
	}

	start := m*60*1000 + s*1000 + ms
	words, wordTimes := parseWordTags(line[closeBracket+1:], start)

	return Line{
		Time:      start,
		Words:     words,
		WordTimes: wordTimes,
	}
}

// parseWordTags strips enhanced LRC word tags ("<01:02.34>word") from text.
// It returns the plain text and, if any tag was found, the start time of
// each word; words before the first tag start at lineTime.
func parseWordTags(text string, lineTime int) (string, []int) {
	if !strings.Contains(text, "<") {
		return strings.TrimSpace(text), nil
	}

	var words []string
	var times []int
	found := false
	current := lineTime
	for _, field := range strings.Fields(text) {
		// a field may carry one or more tags, e.g. "<00:12.50>hi"
		for len(field) > 0 && field[0] == '<' {
			end := strings.IndexByte(field, '>')
			if end < 0 {
				break
			}
			if t, ok := parseTag(field[1:end]); ok {
				current = t
				found = true
			}
			field = field[end+1:]
		}
		if field == "" {
			continue
		}
		words = append(words, field)
		times = append(times, current)
	}
	if !found {
		return strings.TrimSpace(text), nil
	}
	return strings.Join(words, " "), times
}

// parseTag parses "mm:ss.xx" into ms.
func parseTag(tag string) (int, bool) {
	if len(tag) < 7 || tag[2] != ':' || tag[5] != '.' {
		return 0, false
	}
	m, err1 := strconv.Atoi(tag[0:2])
	s, err2 := strconv.Atoi(tag[3:5])
	frac := tag[6:]
	ms, err3 := strconv.Atoi(frac)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, false
	}
	switch len(frac) {
	case 1:
		ms *= 100
	case 2:
		ms *= 10
	}
	return m*60*1000 + s*1000 + ms, true
}

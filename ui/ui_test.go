package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/raitonoberu/sptlrx/config"
	"github.com/raitonoberu/sptlrx/lyrics"
	"github.com/raitonoberu/sptlrx/pool"
)

func newModel(w, h int, state pool.Update) *Model {
	m := &Model{Config: config.New(), w: w, h: h}
	m.Init()
	m.state = state
	return m
}

var song = []lyrics.Line{
	{Time: 10000, Words: "first"},
	{Time: 12000, Words: "tum hi ho", Original: "तुम ही हो"},
	{Time: 14000, Words: ""},
	{Time: 16000, Words: "last"},
}

func TestViewHeight(t *testing.T) {
	for _, h := range []int{1, 2, 3, 5, 24} {
		for idx := range song {
			m := newModel(100, h, pool.Update{Lines: song, Index: idx, Playing: true, Track: "t", Position: 20000, At: time.Now()})
			if got := len(strings.Split(m.View(), "\n")); got != h {
				t.Errorf("h=%d idx=%d: %d rows", h, idx, got)
			}
		}
	}
}

func TestCurrentShowsOriginal(t *testing.T) {
	m := newModel(100, 24, pool.Update{Lines: song, Index: 1, Playing: true, Track: "t", Position: 12500, At: time.Now()})
	view := m.View()
	if !strings.Contains(view, "तुम ही हो") {
		t.Error("original script missing under current line")
	}
	if !strings.Contains(view, noteSymbol) {
		t.Error("empty line should render as note symbol")
	}
}

func TestIntro(t *testing.T) {
	m := newModel(100, 24, pool.Update{Lines: song, Index: 0, Playing: true, Track: "t", Position: 2000, At: time.Now()})
	if !m.inIntro() {
		t.Fatal("expected intro before first line")
	}
	m.state.Position = 10500
	if m.inIntro() {
		t.Fatal("intro should end once first line starts")
	}
}

func TestStatusLine(t *testing.T) {
	m := newModel(100, 24, pool.Update{Artist: "A", Track: "B", Position: 83000, Duration: 225000})
	got := m.statusLine()
	for _, want := range []string{"A — B", "1:23 / 3:45", "⏸"} {
		if !strings.Contains(got, want) {
			t.Errorf("status %q missing %q", got, want)
		}
	}
}

func TestSungWordsEstimate(t *testing.T) {
	lines := []lyrics.Line{{Time: 0, Words: "aa bb cc dd"}, {Time: 2000, Words: "x"}}
	m := newModel(100, 24, pool.Update{Lines: lines, Track: "t"})
	words := strings.Fields(lines[0].Words)
	for pos, want := range map[int]int{0: 1, 400: 1, 600: 2, 1000: 3, 1600: 4, 1999: 4} {
		m.state.Position = pos
		if got := m.sungWords(0, words); got != want {
			t.Errorf("pos %d: %d sung, want %d", pos, got, want)
		}
	}
}

func TestSungWordsExact(t *testing.T) {
	lines := []lyrics.Line{{Time: 0, Words: "a b c", WordTimes: []int{0, 100, 1500}}, {Time: 2000, Words: "x"}}
	m := newModel(100, 24, pool.Update{Lines: lines, Track: "t", Position: 1000})
	if got := m.sungWords(0, strings.Fields(lines[0].Words)); got != 2 {
		t.Errorf("got %d, want 2", got)
	}
}

func TestContextLimit(t *testing.T) {
	var lines []lyrics.Line
	for i := range 20 {
		lines = append(lines, lyrics.Line{Time: (i + 1) * 1000, Words: fmt.Sprintf("line%02d", i)})
	}
	m := newModel(100, 40, pool.Update{Lines: lines, Index: 10, Track: "t", Position: 11000})
	view := m.View()
	for i, want := range map[int]bool{7: false, 8: true, 12: true, 13: false} {
		if strings.Contains(view, fmt.Sprintf("line%02d", i)) != want {
			t.Errorf("line%02d shown = %v", i, !want)
		}
	}
}

func TestStatusKeepsClock(t *testing.T) {
	m := newModel(40, 24, pool.Update{Artist: "Arijit Singh", Track: "Tum Hi Ho (From Aashiqui 2)", Position: 13000, Duration: 262000})
	if got := m.statusLine(); !strings.Contains(got, "0:13 / 4:22") || !strings.Contains(got, "…") {
		t.Errorf("status %q", got)
	}
}

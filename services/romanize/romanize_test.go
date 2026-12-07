package romanize

import (
	"os"
	"testing"

	"github.com/raitonoberu/sptlrx/lyrics"
)

func TestNeeds(t *testing.T) {
	for s, want := range map[string]bool{"hello": false, "café ñ": false, "तुम": true, "君の名": true, "♪ 123": false} {
		if needsRomanizing(s) != want {
			t.Error(s)
		}
	}
}

// TestLive calls Google Translate; run with SPTLRX_LIVE_TESTS=1.
func TestLive(t *testing.T) {
	if os.Getenv("SPTLRX_LIVE_TESTS") == "" {
		t.Skip("set SPTLRX_LIVE_TESTS=1 to run")
	}
	p := New(nil)
	in := []lyrics.Line{{Time: 1, Words: "तुम ही हो"}, {Time: 2, Words: "hello"}, {Time: 3, Words: "君の名は"}, {Time: 4, Words: "希望の歌"}, {Time: 5, Words: "사랑해"}}
	out := p.apply(in)
	for _, l := range out {
		t.Log(l.Time, l.Words)
		if needsRomanizing(l.Words) {
			t.Error("not romanized:", l.Words)
		}
	}
}

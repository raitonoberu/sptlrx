package lyrics

import (
	"strconv"
	"strings"
)

type Provider interface {
	Lyrics(artist, track string) ([]Line, error)
}

type Line struct {
	Time  int    `json:"time"`
	Words string `json:"words"`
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

// A line may carry several timestamps, one per repetition of the words:
// [00:57.32][01:51.00][02:44.20]Oh deserts down below us
func ParseLrcLine(line string) []Line {
	var lines []Line
	for IsTimestampLine(line) {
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

		lines = append(lines, Line{Time: m*60*1000 + s*1000 + ms})
		line = line[closeBracket+1:]
	}

	words := strings.TrimSpace(line)
	for i := range lines {
		lines[i].Words = words
	}
	return lines
}

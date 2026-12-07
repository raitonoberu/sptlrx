package ui

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/raitonoberu/sptlrx/config"
	"github.com/raitonoberu/sptlrx/lyrics"
	"github.com/raitonoberu/sptlrx/pool"

	tea "github.com/charmbracelet/bubbletea"
	gloss "github.com/charmbracelet/lipgloss"
	"github.com/muesli/reflow/truncate"
	"golang.org/x/term"
)

// noteSymbol stands in for instrumental parts: empty lyric lines and the
// intro before the first sung line.
const noteSymbol = "♪"

type Model struct {
	Config  *config.Config
	Channel chan pool.Update

	state pool.Update
	w, h  int

	styleBefore   gloss.Style
	styleCurrent  gloss.Style
	stylePending  gloss.Style
	styleAfter    gloss.Style
	styleOriginal gloss.Style
	styleStatus   gloss.Style
	hAlignment    gloss.Position
	showStatus    bool
}

// tickMsg re-renders the view so the clock and intro marker stay current
// between pool updates.
type tickMsg struct{}

func (m *Model) Init() tea.Cmd {
	style := m.Config.Style
	m.styleBefore = style.Before.Parse()
	m.styleCurrent = style.Current.Parse()
	m.stylePending = style.Pending.Parse()
	m.styleAfter = style.After.Parse()
	m.styleOriginal = style.Original.Parse()
	m.styleStatus = style.Status.Parse()
	m.showStatus = style.StatusBar

	switch style.HAlignment {
	case "left":
		m.hAlignment = gloss.Left
	case "right":
		m.hAlignment = gloss.Right
	default:
		m.hAlignment = gloss.Center
	}

	return tea.Batch(waitForUpdate(m.Channel), m.tick(), tea.HideCursor)
}

func (m *Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		// does not work on Windows!
		m.w, m.h = msg.Width, msg.Height

	case tickMsg:
		cmd = m.tick()

	case pool.Update:
		m.state = msg

		if runtime.GOOS == "windows" {
			w, h, err := term.GetSize(int(os.Stdout.Fd()))
			if err == nil {
				m.w, m.h = w, h
			}
		}
		cmd = waitForUpdate(m.Channel)

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			cmd = tea.Quit

		case "s":
			m.showStatus = !m.showStatus

		case "left":
			m.hAlignment = max(m.hAlignment-0.5, gloss.Left)
		case "right":
			m.hAlignment = min(m.hAlignment+0.5, gloss.Right)

		// manual scrolling, only when lyrics aren't following playback
		case "up":
			if !m.autoScroll() {
				m.state.Index = max(m.state.Index-1, 0)
			}
		case "down":
			if !m.autoScroll() {
				m.state.Index = max(min(m.state.Index+1, len(m.state.Lines)-1), 0)
			}
		}
	}
	return m, cmd
}

func (m *Model) View() string {
	if m.w < 1 || m.h < 1 {
		return ""
	}
	if m.state.Err != nil && !m.Config.IgnoreErrors {
		return gloss.PlaceVertical(
			m.h, gloss.Center,
			m.styleCurrent.
				Align(gloss.Center).
				Width(m.w).
				Render(m.state.Err.Error()),
		)
	}

	height := m.h
	status := m.statusLine()
	if status != "" {
		height -= 2 // blank row + status row
	}

	var rows []string
	switch {
	case len(m.state.Lines) > 0:
		rows = m.lyricRows(height)
	case m.state.Track != "":
		rows = centered(m.render(m.styleBefore, "no lyrics found"), height)
	default:
		rows = make([]string, height)
	}

	if status != "" {
		rows = append(rows, "", status)
	}
	return strings.Join(rows, "\n")
}

// lyricRows lays out exactly height rows: the current line in the middle,
// sung lines above it and upcoming lines below.
func (m *Model) lyricRows(height int) []string {
	lines := m.state.Lines
	idx := m.state.Index

	var current []string
	lastBefore, firstAfter := idx-1, idx+1
	if m.inIntro() {
		// nothing sung yet: don't highlight the first line too early
		current = m.render(m.styleCurrent, noteSymbol)
		lastBefore, firstAfter = -1, 0
	} else {
		current = m.renderCurrent(idx)
	}
	if len(current) > height {
		current = current[:height]
	}

	gap := make([]string, max(m.Config.Style.Spacing, 0))
	// context limits how many lines surround the current one (0 = no limit)
	context := m.Config.Style.Context
	if context <= 0 {
		context = len(lines)
	}
	beforeHeight := (height - len(current)) / 2
	afterHeight := height - beforeHeight - len(current)

	// walk backwards from the current line, keeping the rows closest to it
	var before []string
	for i := lastBefore; i >= 0 && i > lastBefore-context && len(before) < beforeHeight; i-- {
		block := append(m.render(m.styleBefore, lines[i].Words), gap...)
		before = append(block, before...)
	}
	before = padTop(before, beforeHeight)

	var after []string
	for i := firstAfter; i < len(lines) && i < firstAfter+context && len(after) < afterHeight; i++ {
		after = append(after, gap...)
		after = append(after, m.render(m.styleAfter, lines[i].Words)...)
	}
	after = padBottom(after, afterHeight)

	rows := make([]string, 0, height)
	rows = append(rows, before...)
	rows = append(rows, current...)
	return append(rows, after...)
}

// renderCurrent renders the current line (word by word if enabled) and,
// if it was romanized, the original script below it.
func (m *Model) renderCurrent(idx int) []string {
	line := m.state.Lines[idx]
	var rows []string
	if m.wordByWord() && strings.TrimSpace(line.Words) != "" {
		words := strings.Fields(line.Words)
		sung := m.sungWords(idx, words)
		text := m.styleCurrent.Render(strings.Join(words[:sung], " "))
		if sung < len(words) {
			if sung > 0 {
				text += " "
			}
			text += m.stylePending.Render(strings.Join(words[sung:], " "))
		}
		rows = m.render(gloss.NewStyle(), text)
	} else {
		rows = m.render(m.styleCurrent, line.Words)
	}
	if m.Config.Style.ShowOriginal && line.Original != "" && line.Original != line.Words {
		rows = append(rows, m.render(m.styleOriginal, line.Original)...)
	}
	return rows
}

// render wraps text to the lyrics column and places it in the terminal.
func (m *Model) render(style gloss.Style, text string) []string {
	if strings.TrimSpace(text) == "" {
		text = noteSymbol
	}
	width := m.columnWidth()
	rows := strings.Split(style.Width(width).Align(m.hAlignment).Render(text), "\n")
	if width < m.w {
		for i, row := range rows {
			rows[i] = gloss.PlaceHorizontal(m.w, m.hAlignment, row)
		}
	}
	return rows
}

// Word timing estimate, used when the lyrics only have line timestamps.
const (
	msPerWord   = 600  // slowest pace assumed when a line is followed by a gap
	minLineSpan = 1500 // shortest time a line is assumed to take
)

// sungWords returns how many of the current line's words have started.
// Exact with word timestamps; otherwise words are spread over the line by
// character count, capped so a long instrumental gap doesn't stall them.
func (m *Model) sungWords(idx int, words []string) int {
	lines := m.state.Lines
	line := lines[idx]
	pos := m.position()

	if len(line.WordTimes) == len(words) {
		n := 0
		for n < len(words) && line.WordTimes[n] <= pos {
			n++
		}
		return n
	}

	span := max(len(words)*msPerWord, minLineSpan)
	if idx+1 < len(lines) {
		span = min(span, lines[idx+1].Time-line.Time)
	}
	elapsed := pos - line.Time
	if elapsed < 0 || span <= 0 {
		return 0
	}

	total := 0
	for _, w := range words {
		total += len([]rune(w))
	}
	// word i starts once elapsed covers the characters before it
	n, before := 0, 0
	for n < len(words) && before*span <= elapsed*total {
		before += len([]rune(words[n]))
		n++
	}
	return n
}

// wordByWord reports whether the current line is revealed word by word.
func (m *Model) wordByWord() bool {
	return m.Config.Style.WordByWord && m.state.Track != "" && lyrics.Timesynced(m.state.Lines)
}

// columnWidth is the width lyrics are wrapped to.
func (m *Model) columnWidth() int {
	if w := m.Config.Style.MaxWidth; w > 0 && w < m.w {
		return w
	}
	return m.w
}

// statusLine is "♫ Artist — Track · 1:23 / 3:45", or "" when hidden.
func (m *Model) statusLine() string {
	if !m.showStatus || m.state.Track == "" || m.h < 4 {
		return ""
	}
	title := m.state.Track
	if m.state.Artist != "" {
		title = m.state.Artist + " — " + title
	}
	clock := formatTime(m.position())
	if m.state.Duration > 0 {
		clock += " / " + formatTime(m.state.Duration)
	}
	icon := "♫"
	if !m.state.Playing {
		icon = "⏸"
	}
	// shorten the title, never the clock
	tail := " · " + clock
	room := max(m.w-gloss.Width(icon+" "+tail), 1)
	text := truncate.StringWithTail(icon+" "+title, uint(room), "…") + tail
	text = truncate.String(text, uint(m.w))
	return m.styleStatus.Width(m.w).Align(m.hAlignment).Render(text)
}

// position estimates the playback position (ms) now, from the last update.
func (m *Model) position() int {
	pos := m.state.Position
	if m.state.Playing && !m.state.At.IsZero() {
		pos += int(time.Since(m.state.At).Milliseconds())
	}
	if m.state.Duration > 0 {
		pos = min(pos, m.state.Duration)
	}
	return pos
}

// inIntro reports whether playback hasn't reached the first lyric line yet.
func (m *Model) inIntro() bool {
	lines := m.state.Lines
	return m.state.Index == 0 && lyrics.Timesynced(lines) &&
		m.state.Track != "" && m.position() < lines[0].Time
}

// autoScroll reports whether the view follows playback.
func (m *Model) autoScroll() bool {
	return m.state.Playing && lyrics.Timesynced(m.state.Lines)
}

func (m *Model) tick() tea.Cmd {
	interval := max(m.Config.TimerInterval, 50)
	if m.Config.Style.WordByWord {
		interval = min(interval, 100) // words change faster than lines
	}
	return tea.Tick(time.Duration(interval)*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
}

func formatTime(ms int) string {
	s := ms / 1000
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// centered pads rows to height with the block in the middle.
func centered(rows []string, height int) []string {
	top := max((height-len(rows))/2, 0)
	return padBottom(padTop(rows, len(rows)+top), height)
}

func padTop(rows []string, height int) []string {
	if len(rows) >= height {
		return rows[len(rows)-height:]
	}
	return append(make([]string, height-len(rows)), rows...)
}

func padBottom(rows []string, height int) []string {
	if len(rows) >= height {
		return rows[:height]
	}
	return append(rows, make([]string, height-len(rows))...)
}

func waitForUpdate(ch chan pool.Update) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

package config

import (
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/raitonoberu/sptlrx/player"
	"github.com/raitonoberu/sptlrx/services/browser"
	"github.com/raitonoberu/sptlrx/services/mopidy"
	"github.com/raitonoberu/sptlrx/services/mpd"
	"github.com/raitonoberu/sptlrx/services/mpris"
	"github.com/raitonoberu/sptlrx/services/spotify"

	gloss "github.com/charmbracelet/lipgloss"
	"github.com/creasty/defaults"
	"gopkg.in/yaml.v2"
)

var (
	Directory string
	Path      string
)

func init() {
	d, err := os.UserConfigDir()
	if err != nil {
		panic(err)
	}
	Directory = path.Join(d, "sptlrx")
	Path = path.Join(Directory, "config.yaml")
}

type Config struct {
	Player       string `default:"spotify" yaml:"player"`
	IgnoreErrors bool   `default:"true" yaml:"ignoreErrors"`
	// Rewrite non-Latin scripts in Latin letters (sends lyrics to Google Translate).
	Romanize       bool `default:"true" yaml:"romanize"`
	TimerInterval  int  `default:"200" yaml:"timerInterval"`
	UpdateInterval int  `default:"2000" yaml:"updateInterval"`

	Style struct {
		HAlignment string `default:"center" yaml:"hAlignment"`
		// MaxWidth caps the lyrics column width (0 = full terminal width).
		MaxWidth int `default:"80" yaml:"maxWidth"`
		// Spacing is the number of blank rows between lyric lines.
		Spacing int `default:"1" yaml:"spacing"`
		// ShowOriginal shows the original script under a romanized current line.
		ShowOriginal bool `default:"true" yaml:"showOriginal"`
		// StatusBar shows artist, track and time at the bottom (toggle with "s").
		StatusBar bool `default:"true" yaml:"statusBar"`
		// WordByWord reveals the current line word by word as it is sung.
		WordByWord bool `default:"true" yaml:"wordByWord"`
		// Context is how many lines to show above and below the current one
		// (0 = fill the screen).
		Context int `default:"2" yaml:"context"`

		// Defaults are deliberately muted: no colors, no bold.
		Before  Style `default:"{\"faint\": true}" yaml:"before"`
		Current Style `default:"{}" yaml:"current"`
		// Pending styles the not-yet-sung words of the current line.
		Pending  Style `default:"{\"faint\": true}" yaml:"pending"`
		After    Style `default:"{\"faint\": true}" yaml:"after"`
		Original Style `default:"{\"faint\": true}" yaml:"original"`
		Status   Style `default:"{\"faint\": true}" yaml:"status"`
	} `yaml:"style"`

	Pipe struct {
		Length   int    `yaml:"length"`
		Overflow string `default:"word" yaml:"overflow"`
	} `yaml:"pipe"`

	Mpd struct {
		Address  string `default:"127.0.0.1:6600" yaml:"address"`
		Password string `yaml:"password"`
	} `yaml:"mpd"`

	Mopidy struct {
		Address string `default:"127.0.0.1:6680" yaml:"address"`
	} `yaml:"mopidy"`

	Mpris struct {
		Players []string `default:"[]" yaml:"players"`
	} `yaml:"mpris"`

	Browser struct {
		Port int `default:"8974" yaml:"port"`
	} `yaml:"browser"`

	Local struct {
		Folder string `yaml:"folder"`
	} `yaml:"local"`
}

func New() *Config {
	config := &Config{}
	defaults.Set(config)
	return config
}

func Load() (*Config, error) {
	file, err := os.Open(Path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	config := &Config{}
	err = yaml.NewDecoder(file).Decode(config)
	return config, err
}

func Save(config *Config) error {
	err := os.MkdirAll(Directory, os.ModePerm)
	if err != nil {
		return err
	}

	file, err := os.Create(Path)
	if err != nil {
		return err
	}
	defer file.Close()

	return yaml.NewEncoder(file).Encode(config)
}

// https://stackoverflow.com/a/56080478
func (c *Config) UnmarshalYAML(f func(interface{}) error) error {
	defaults.Set(c)

	type plain Config
	if err := f((*plain)(c)); err != nil {
		return err
	}

	return nil
}

type Style struct {
	Background string `yaml:"background"`
	Foreground string `yaml:"foreground"`

	Bold          bool `yaml:"bold"`
	Italic        bool `yaml:"italic"`
	Underline     bool `yaml:"underline"`
	Strikethrough bool `yaml:"strikethrough"`
	Blink         bool `yaml:"blink"`
	Faint         bool `yaml:"faint"`
}

func (s Style) Parse() gloss.Style {
	var style gloss.Style
	if s.Background != "" && validateColor(s.Background) {
		style = style.Background(gloss.Color(s.Background))
		style.ColorWhitespace(false)
	}
	if s.Foreground != "" && validateColor(s.Foreground) {
		style = style.Foreground(gloss.Color(s.Foreground))
	}

	if s.Bold {
		style = style.Bold(true)
	}
	if s.Italic {
		style = style.Italic(true)
	}
	if s.Underline {
		style = style.Underline(true)
	}
	if s.Strikethrough {
		style = style.Strikethrough(true)
	}
	if s.Blink {
		style = style.Blink(true)
	}
	if s.Faint {
		style = style.Faint(true)
	}

	return style
}

func validateColor(color string) bool {
	if _, err := strconv.Atoi(color); err == nil {
		return true
	}
	if strings.HasPrefix(color, "#") {
		return true
	}
	return false
}

// GetPlayer returns a player based on config values
func GetPlayer(conf *Config) (player.Player, error) {
	switch conf.Player {
	case "spotify":
		return spotify.New()
	case "mpd":
		return mpd.New(conf.Mpd.Address, conf.Mpd.Password), nil
	case "mopidy":
		return mopidy.New(conf.Mopidy.Address), nil
	case "mpris":
		return mpris.New(conf.Mpris.Players)
	case "browser":
		return browser.New(conf.Browser.Port)
	}
	return nil, fmt.Errorf("unknown player: \"%s\"", conf.Player)
}

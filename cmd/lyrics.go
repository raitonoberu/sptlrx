package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var lyricsCmd = &cobra.Command{
	Use:   "lyrics",
	Short: "Print the lyrics for a track as JSON and exit",

	RunE: func(cmd *cobra.Command, args []string) error {
		conf, err := loadConfig(cmd)
		if err != nil {
			return fmt.Errorf("couldn't load config: %w", err)
		}
		provider, err := loadProvider(conf)
		if err != nil {
			return fmt.Errorf("couldn't load provider: %w", err)
		}

		artist, track := flagLyricsArtist, flagLyricsTrack
		if artist == "" && track == "" {
			player, err := loadPlayer(conf)
			if err != nil {
				return fmt.Errorf("couldn't load player: %w", err)
			}
			state, err := player.State()
			if err != nil {
				return fmt.Errorf("couldn't get state: %w", err)
			}
			if state == nil {
				return errors.New("nothing is playing")
			}
			artist, track = state.Artist, state.Track
		}

		lines, err := provider.Lyrics(artist, track)
		if err != nil {
			return fmt.Errorf("couldn't get lyrics: %w", err)
		}
		return json.NewEncoder(os.Stdout).Encode(lines)
	},
}

var (
	flagLyricsArtist string
	flagLyricsTrack  string
)

func init() {
	lyricsCmd.Flags().StringVar(
		&flagLyricsArtist, "artist", "", "artist name (default: from the player)",
	)
	lyricsCmd.Flags().StringVar(
		&flagLyricsTrack, "track", "", "track name (default: from the player)",
	)
}

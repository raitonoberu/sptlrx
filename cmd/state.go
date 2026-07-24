package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var stateCmd = &cobra.Command{
	Use:   "state",
	Short: "Start printing the player state as JSON lines to stdout",

	RunE: func(cmd *cobra.Command, args []string) error {
		conf, err := loadConfig(cmd)
		if err != nil {
			return fmt.Errorf("couldn't load config: %w", err)
		}
		player, err := loadPlayer(conf)
		if err != nil {
			return fmt.Errorf("couldn't load player: %w", err)
		}

		enc := json.NewEncoder(os.Stdout)
		ticker := time.NewTicker(
			time.Millisecond * time.Duration(conf.UpdateInterval),
		)
		for ; true; <-ticker.C {
			state, err := player.State()
			if err != nil {
				if !conf.IgnoreErrors {
					fmt.Fprintln(os.Stderr, err.Error())
				}
				continue
			}
			if state == nil {
				continue
			}
			if err := enc.Encode(state); err != nil {
				return err
			}
		}
		return nil
	},
}

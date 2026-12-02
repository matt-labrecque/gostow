/*
Copyright © 2026 Matt Labrecque <ml@mlabrecque.dev>

*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initalize a new management repository",
	Long: `Create a new dotfile repository at the given location.
	Use --location to override the configured repository location.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dotfileDir, err := repoDir(cmd)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(dotfileDir, 0755); err != nil {
			return fmt.Errorf("create dotfile repository: %w", err)
		}

		tomlFile := filepath.Join(dotfileDir, "dotfiles.toml")
		if err := os.WriteFile(tomlFile, nil, 0644); err != nil {
			return fmt.Errorf("create dotfile toml file: %w", err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Dotfile repository created at %s\n", dotfileDir)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}

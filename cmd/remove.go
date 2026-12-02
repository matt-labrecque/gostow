/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// removeCmd represents the remove command
var removeCmd = &cobra.Command{
	Use:   "remove <entry>",
	Short: "Delete an entry from the dotfile repository",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		entry := args[0]
		if !filepath.IsLocal(entry) || entry == "." || filepath.Base(entry) != entry {
			return fmt.Errorf("invalid repository entry %q: expected a single name, not a path", entry)
		}

		repo, err := repoDir(cmd)
		if err != nil {
			return err
		}

		p := filepath.Join(repo, entry)
		if _, err := os.Lstat(p); err != nil {
			return fmt.Errorf("remove %q: %w", entry, err)
		}

		if err := os.RemoveAll(p); err != nil {
			return fmt.Errorf("remove %q: %w", entry, err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Removed %s from dotfiles repository at %s\n", entry, repo)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}

/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/matt-labrecque/gostow/internal/environment"
	toml "github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
)

// statusCmd represents the status command
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Lists all configurations and their status of deployment",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		repo, err := repoDir(cmd)
		if err != nil {
			log.Fatal(err)
		}

		// Confirm dotfile config file exists
		declarationFile := filepath.Join(repo, "dotfiles.toml")
		f, err := os.Stat(declarationFile)
		if err != nil || f.IsDir() {
			fmt.Println("Error: dotfile repo does not exist")
			os.Exit(1)
		}
		// At this point we know the file exists
		data, err := os.ReadFile(declarationFile)
		if err != nil {
			log.Fatalf("read %s: %v", declarationFile, err)
		}

		var config dotfilesConfig
		if err := toml.Unmarshal(data, &config); err != nil {
			log.Fatalf("parse %s: %v", declarationFile, err)
		}

		// Map iteration is unordered, so sort for stable CLI output.
		profiles := make([]string, 0, len(config.Profiles))
		for name := range config.Profiles {
			profiles = append(profiles, name)
		}
		sort.Strings(profiles)

		home, err := environment.Home()
		if err != nil {
			log.Fatal(err)
		}

		out := cmd.OutOrStdout()
		for _, name := range profiles {
			status, err := profileDeploymentStatus(config.Profiles[name], config.Packages, repo, home)
			if err != nil {
				fmt.Fprintf(out, "%s: invalid (%v)\n", name, err)
				continue
			}
			fmt.Fprintf(out, "%s: %s\n", name, status)
		}
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// statusCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// statusCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

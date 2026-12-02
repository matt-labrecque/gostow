package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/matt-labrecque/gostow/internal/environment"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func repoDir(cmd *cobra.Command) (string, error) {
	configFile, err := cmd.Flags().GetString("config")
	if err != nil {
		return "", err
	}
	useDefault := !cmd.Flags().Changed("config")
	if useDefault {
		configHome, err := environment.XDGConfig()
		if err != nil {
			return "", err
		}
		configFile = filepath.Join(configHome, "gostow", "config.yaml")
	} else if configFile == "" {
		return "", errors.New("--config requires a non-empty path")
	}

	cfg := viper.New()
	cfg.SetConfigFile(configFile)
	if err := cfg.ReadInConfig(); err != nil && !(useDefault && errors.Is(err, fs.ErrNotExist)) {
		return "", fmt.Errorf("read config %q: %w", configFile, err)
	}

	cfg.SetDefault("repo_dir", "~/dotfiles")
	if err := cfg.BindPFlag("repo_dir", cmd.Flags().Lookup("location")); err != nil {
		return "", err
	}
	path, ok := cfg.Get("repo_dir").(string)
	if !ok || path == "" {
		return "", errors.New("repository location (repo_dir or --location) must be a non-empty path")
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	home, err := environment.Home()
	if err != nil {
		return "", err
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
}

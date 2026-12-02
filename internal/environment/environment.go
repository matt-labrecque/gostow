package environment

import (
	"os"
	"path/filepath"
	"runtime"
)

// Home returns the current user's home directory.
func Home() (string, error) {
	return os.UserHomeDir()
}

// XDGConfig returns XDG_CONFIG_HOME or defaults to ~/.config.
func XDGConfig() (string, error) {
	return xdgPath("XDG_CONFIG_HOME", ".config")
}

// XDGData returns XDG_DATA_HOME or defaults to ~/.local/share.
func XDGData() (string, error) {
	return xdgPath("XDG_DATA_HOME", ".local/share")
}

// XDGState returns XDG_STATE_HOME or defaults to ~/.local/state.
func XDGState() (string, error) {
	return xdgPath("XDG_STATE_HOME", ".local/state")
}

// XDGCache returns XDG_CACHE_HOME or defaults to ~/.cache.
func XDGCache() (string, error) {
	return xdgPath("XDG_CACHE_HOME", ".cache")
}

// Bin returns the user's local executable directory, ~/.local/bin.
func Bin() (string, error) {
	return homePath(".local/bin")
}

// Repo returns the absolute path to the repository.
func Repo(path string) (string, error) {
	return filepath.Abs(path)
}

// OS returns the program's target operating system.
func OS() string {
	return runtime.GOOS
}

// Arch returns the program's target architecture.
func Arch() string {
	return runtime.GOARCH
}

func xdgPath(key, fallback string) (string, error) {
	if value := os.Getenv(key); filepath.IsAbs(value) {
		return filepath.Clean(value), nil
	}

	return homePath(fallback)
}

func homePath(relative string) (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, relative), nil
}

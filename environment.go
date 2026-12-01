package environment

import (
    "os"
    "path/filepath"
    "runtime"
)

type Environment struct {
    Home      string
    Config    string
    Cache     string
    XDGConfig string
    XDGData   string
    XDGState  string
    XDGCache  string
    Bin       string
    Repo      string
    OS        string
    Arch      string
}

func Resolve(repo string) (Environment, error) {
    home, err := os.UserHomeDir()
    if err != nil {
        return Environment{}, err
    }

    config, err := os.UserConfigDir()
    if err != nil {
        return Environment{}, err
    }

    cache, err := os.UserCacheDir()
    if err != nil {
        return Environment{}, err
    }

    repo, err = filepath.Abs(repo)
    if err != nil {
        return Environment{}, err
    }

    return Environment{
        Home:   home,
        Config: config,
        Cache:  cache,
        Repo:   repo,
        OS:     runtime.GOOS,
        Arch:   runtime.GOARCH,

        XDGConfig: xdgPath(
            "XDG_CONFIG_HOME", home, ".config",
        ),
        XDGData: xdgPath(
            "XDG_DATA_HOME", home, ".local/share",
        ),
        XDGState: xdgPath(
            "XDG_STATE_HOME", home, ".local/state",
        ),
        XDGCache: xdgPath(
            "XDG_CACHE_HOME", home, ".cache",
        ),

        Bin: filepath.Join(home, ".local", "bin"),
    }, nil
}

func xdgPath(key, home, fallback string) string {
    if value := os.Getenv(key); filepath.IsAbs(value) {
        return filepath.Clean(value)
    }

    return filepath.Join(home, fallback)
}

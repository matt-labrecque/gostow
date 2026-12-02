package environment

import (
	"path/filepath"
	"testing"
)

func TestXDGPaths(t *testing.T) {
	home := t.TempDir()
	override := t.TempDir()
	for _, tt := range []struct {
		key      string
		fallback string
		get      func() (string, error)
	}{
		{"XDG_CONFIG_HOME", ".config", XDGConfig},
		{"XDG_DATA_HOME", ".local/share", XDGData},
		{"XDG_STATE_HOME", ".local/state", XDGState},
		{"XDG_CACHE_HOME", ".cache", XDGCache},
	} {
		t.Run(tt.key, func(t *testing.T) {
			for _, tc := range []struct {
				name  string
				home  string
				value string
				want  string
			}{
				{"default", home, "", filepath.Join(home, tt.fallback)},
				{"relative", home, "relative/path", filepath.Join(home, tt.fallback)},
				{"absolute without home", "", override + "/./custom/", filepath.Join(override, "custom")},
			} {
				t.Run(tc.name, func(t *testing.T) {
					t.Setenv("HOME", tc.home)
					t.Setenv(tt.key, tc.value)
					got, err := tt.get()
					if err != nil || got != tc.want {
						t.Fatalf("got (%q, %v), want (%q, nil)", got, err, tc.want)
					}
				})
			}

			t.Run("missing home", func(t *testing.T) {
				t.Setenv("HOME", "")
				t.Setenv(tt.key, "")
				if _, err := tt.get(); err == nil {
					t.Fatal("expected an error when neither home nor an absolute override is set")
				}
			})
		})
	}
}

func TestHomePaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, tt := range []struct {
		name string
		get  func() (string, error)
		want string
	}{
		{"Home", Home, home},
		{"Bin", Bin, filepath.Join(home, ".local", "bin")},
	} {
		got, err := tt.get()
		if err != nil || got != tt.want {
			t.Errorf("%s() = (%q, %v), want (%q, nil)", tt.name, got, err, tt.want)
		}
	}
}

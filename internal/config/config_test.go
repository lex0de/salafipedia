// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/config/config_test.go

package config

import (
	"path/filepath"
	"testing"
	"time"
)

func TestConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name       string
		flags, env map[string]string
		invalid    bool
	}{
		{"defaults", nil, nil, false},
		{"environment", nil, map[string]string{"SHIAPEDIA_LISTEN": "127.0.0.1:9090", "SHIAPEDIA_READ_TIMEOUT": "3s"}, false},
		{"flags override", map[string]string{"listen": "127.0.0.1:9091", "timeout": "1s"}, map[string]string{"SHIAPEDIA_LISTEN": "invalid"}, false},
		{"empty data", map[string]string{"data-dir": ""}, nil, true},
		{"invalid listen", nil, map[string]string{"SHIAPEDIA_LISTEN": "localhost"}, true},
		{"invalid port", map[string]string{"listen": "localhost:0"}, nil, true},
		{"unsafe base", map[string]string{"base-url": "javascript:alert(1)"}, nil, true},
		{"base credentials", map[string]string{"base-url": "https://user:secret@example.org"}, nil, true},
		{"base path", map[string]string{"base-url": "https://example.org/app"}, nil, true},
		{"duration", map[string]string{"timeout": "-1s"}, nil, true},
		{"duration limit", map[string]string{"write-timeout": "6m"}, nil, true},
		{"invalid log", nil, map[string]string{"SHIAPEDIA_LOG_LEVEL": "all"}, true},
		{"relative xdg", nil, map[string]string{"XDG_DATA_HOME": "relative"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := Load(tc.flags, func(key string) (string, bool) { v, ok := tc.env[key]; return v, ok })
			if (err != nil) != tc.invalid {
				t.Fatalf("config=%+v err=%v", c, err)
			}
			if err == nil {
				if !filepath.IsAbs(c.DataDir) || c.Timeout <= 0 {
					t.Fatal(c)
				}
				if tc.name == "defaults" && (c.Listen != "127.0.0.1:8080" || c.ReadTimeout != 10*time.Second) {
					t.Fatal(c)
				}
				if tc.name == "flags override" && c.Listen != "127.0.0.1:9091" {
					t.Fatal(c)
				}
			}
		})
	}
	root := t.TempDir()
	c, err := Load(nil, func(key string) (string, bool) { return root, key == "XDG_DATA_HOME" })
	if err != nil || c.DataDir != filepath.Join(root, "shiapedia-production") {
		t.Fatalf("XDG=%+v err=%v", c, err)
	}
}

func TestExplicitDataWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	dir := t.TempDir()
	for _, tc := range []struct{ flags, env map[string]string }{
		{map[string]string{"data-dir": dir}, map[string]string{"XDG_DATA_HOME": "ignored-relative-default"}},
		{nil, map[string]string{"SHIAPEDIA_DATA_DIR": dir}},
		{nil, map[string]string{"XDG_DATA_HOME": dir}},
	} {
		cfg, err := Load(tc.flags, func(key string) (string, bool) { value, ok := tc.env[key]; return value, ok })
		if err != nil || cfg.DataDir == "" {
			t.Fatalf("explicit/default XDG directory must not require HOME: %+v %v", cfg, err)
		}
	}
}

func TestLegacyEnvironmentCannotSelectOldProduction(t *testing.T) {
	root := t.TempDir()
	c, err := Load(nil, func(key string) (string, bool) {
		switch key {
		case "SALAFIPEDIA_DATA_DIR":
			return "/private/old-production", true
		case "XDG_DATA_HOME":
			return root, true
		}
		return "", false
	})
	if err != nil || c.DataDir != filepath.Join(root, "shiapedia-production") {
		t.Fatal(c, err)
	}
}

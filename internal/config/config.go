// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/config/config.go

// Package config resolves flags over environment over validated local defaults.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config is validated before any filesystem/database mutation.
type Config struct {
	DataDir, Manifest, Listen, BaseURL string
	LogLevel                           slog.Level
	ReadTimeout, WriteTimeout, Timeout time.Duration
	JSON                               bool
}

// Load accepts only explicitly supplied flags. Lookup permits deterministic tests.
func Load(flags map[string]string, lookup func(string) (string, bool)) (Config, error) {
	var c Config
	data, configured := flags["data-dir"]
	if !configured {
		data, configured = lookup("SHIAPEDIA_DATA_DIR")
	}
	if !configured {
		if xdg, ok := lookup("XDG_DATA_HOME"); ok && xdg != "" {
			if !filepath.IsAbs(xdg) {
				return c, fmt.Errorf("XDG_DATA_HOME must be absolute")
			}
			data = filepath.Join(xdg, "shiapedia-production")
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return c, err
			}
			data = filepath.Join(home, ".local", "share", "shiapedia-production")
		}
	}
	value := func(flag, env, fallback string) string {
		if v, ok := flags[flag]; ok {
			return v
		}
		if env != "" {
			if v, ok := lookup("SHIAPEDIA_" + env); ok {
				return v
			}
		}
		return fallback
	}
	c.DataDir = data
	if strings.TrimSpace(c.DataDir) == "" {
		return c, fmt.Errorf("data directory is empty")
	}
	absolute, err := filepath.Abs(c.DataDir)
	if err != nil {
		return c, err
	}
	c.DataDir = absolute
	c.Manifest = value("manifest", "", "")
	c.Listen = value("listen", "LISTEN", "127.0.0.1:8080")
	_, port, err := net.SplitHostPort(c.Listen)
	if err != nil {
		return c, fmt.Errorf("listen requires host:port: %w", err)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return c, fmt.Errorf("invalid listen port")
	}
	c.BaseURL = value("base-url", "BASE_URL", "http://127.0.0.1:8080")
	u, err := url.Parse(c.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return c, fmt.Errorf("base URL must be an HTTP(S) origin without credentials")
	}
	c.BaseURL = strings.TrimSuffix(c.BaseURL, "/")
	level := value("log-level", "LOG_LEVEL", "info")
	switch strings.ToLower(level) {
	case "debug":
		c.LogLevel = slog.LevelDebug
	case "info":
		c.LogLevel = slog.LevelInfo
	case "warn":
		c.LogLevel = slog.LevelWarn
	case "error":
		c.LogLevel = slog.LevelError
	default:
		return c, fmt.Errorf("invalid log level")
	}
	for _, item := range []struct {
		flag, env, fallback string
		target              *time.Duration
	}{
		{"read-timeout", "READ_TIMEOUT", "10s", &c.ReadTimeout}, {"write-timeout", "WRITE_TIMEOUT", "15s", &c.WriteTimeout}, {"timeout", "", "2s", &c.Timeout},
	} {
		v, err := time.ParseDuration(value(item.flag, item.env, item.fallback))
		if err != nil || v <= 0 || v > 5*time.Minute {
			return c, fmt.Errorf("%s must be positive and at most 5m", item.flag)
		}
		*item.target = v
	}
	c.JSON, err = strconv.ParseBool(value("json", "", "false"))
	if err != nil {
		return c, err
	}
	return c, nil
}

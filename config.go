package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

const configVersion = 2

// KeyConfig is one key shown on the overlay. X and Y are only used in the
// custom layout; in the keyboard layout the key sits where it is on a real
// keyboard. An empty Color means "use the accent color".
type KeyConfig struct {
	ID    string   `json:"id"`
	Color string   `json:"color"`
	X     *float64 `json:"x,omitempty"`
	Y     *float64 `json:"y,omitempty"`
}

type IdleConfig struct {
	Mode    string `json:"mode"`    // "always", "fade" or "hide"
	Delay   int    `json:"delay"`   // seconds without key presses
	Opacity int    `json:"opacity"` // overlay opacity while faded, 0..100
}

// Config is persisted as config.json. Normalize validates every field, so
// the overlay never receives values it cannot render.
type Config struct {
	Version      int         `json:"version"`
	Port         int         `json:"port"`
	Style        string      `json:"style"`  // "dark" or "light"
	Theme        string      `json:"theme"`  // "classic", "pixel", "sticker" or "doodle"
	Accent       string      `json:"accent"` // #RRGGBB
	Size         int         `json:"size"`
	Gap          int         `json:"gap"`
	Radius       int         `json:"radius"`
	Opacity      int         `json:"opacity"` // idle key background, 0..100
	PressEffect  bool        `json:"pressEffect"`
	Layout       string      `json:"layout"` // "keyboard" or "custom"
	Keys         []KeyConfig `json:"keys"`
	Glow         bool        `json:"glow"`
	GlowStrength int         `json:"glowStrength"` // 0..100
	Wave         bool        `json:"wave"`
	Idle         IdleConfig  `json:"idle"`
}

func defaultKeys() []KeyConfig {
	return []KeyConfig{{ID: "KeyW"}, {ID: "KeyA"}, {ID: "KeyS"}, {ID: "KeyD"}}
}

func DefaultConfig() Config {
	return Config{
		Version:      configVersion,
		Port:         7878,
		Style:        "dark",
		Theme:        "classic",
		Accent:       "#EF9F27",
		Size:         64,
		Gap:          8,
		Radius:       12,
		Opacity:      55,
		PressEffect:  true,
		Layout:       "keyboard",
		Keys:         defaultKeys(),
		Glow:         true,
		GlowStrength: 50,
		Wave:         true,
		Idle:         IdleConfig{Mode: "always", Delay: 5, Opacity: 25},
	}
}

// validThemes are the key looks the overlay can draw. "classic" is the
// original look, which still follows Style, Radius and Opacity.
var validThemes = map[string]bool{"classic": true, "pixel": true, "sticker": true, "doodle": true}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

const maxKeys = 120

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// gridPos snaps a custom position to the quarter-unit grid.
func gridPos(p *float64) *float64 {
	if p == nil || math.IsNaN(*p) || math.IsInf(*p, 0) {
		return nil
	}
	v := math.Round(*p*4) / 4
	v = math.Max(0, math.Min(60, v))
	return &v
}

func (c *Config) Normalize() {
	d := DefaultConfig()
	c.Version = configVersion
	if c.Port < 1024 || c.Port > 65535 {
		c.Port = d.Port
	}
	if c.Style != "dark" && c.Style != "light" {
		c.Style = d.Style
	}
	if !validThemes[c.Theme] {
		c.Theme = d.Theme
	}
	if !hexColor.MatchString(c.Accent) {
		c.Accent = d.Accent
	}
	c.Size = clamp(c.Size, 24, 200)
	c.Gap = clamp(c.Gap, 0, 40)
	c.Radius = clamp(c.Radius, 0, 40)
	c.Opacity = clamp(c.Opacity, 0, 100)
	if c.Layout != "keyboard" && c.Layout != "custom" {
		c.Layout = d.Layout
	}
	if c.Keys == nil {
		c.Keys = defaultKeys()
	}
	seen := map[string]bool{}
	keys := make([]KeyConfig, 0, len(c.Keys))
	for _, k := range c.Keys {
		if catalogByID[k.ID] == nil || seen[k.ID] || len(keys) >= maxKeys {
			continue
		}
		seen[k.ID] = true
		if !hexColor.MatchString(k.Color) {
			k.Color = ""
		}
		k.X, k.Y = gridPos(k.X), gridPos(k.Y)
		if k.X == nil || k.Y == nil {
			k.X, k.Y = nil, nil
		}
		keys = append(keys, k)
	}
	c.Keys = keys
	c.GlowStrength = clamp(c.GlowStrength, 0, 100)
	if c.Idle.Mode != "always" && c.Idle.Mode != "fade" && c.Idle.Mode != "hide" {
		c.Idle.Mode = d.Idle.Mode
	}
	c.Idle.Delay = clamp(c.Idle.Delay, 1, 120)
	c.Idle.Opacity = clamp(c.Idle.Opacity, 0, 100)
}

func (c Config) KeyIDs() []string {
	ids := make([]string, len(c.Keys))
	for i, k := range c.Keys {
		ids[i] = k.ID
	}
	return ids
}

// parseConfig reads any config version. Fields missing from older files keep
// their defaults, so a v1 file (WASD only) keeps its look and gains the new
// options switched to sensible values.
func parseConfig(data []byte) (Config, error) {
	cfg := DefaultConfig()
	var probe struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), err
	}
	if probe.Version < 2 {
		// v1 had no effects; keep the overlay looking the same after updating.
		cfg.Glow = false
		cfg.Wave = false
	}
	cfg.Normalize()
	return cfg, nil
}

type ConfigStore struct {
	mu      sync.Mutex
	path    string
	cfg     Config
	loadErr error // set when the file exists but could not be read
}

// configPath prefers the folder next to the exe (portable use). If that folder
// is not writable, it falls back to the user's config directory.
func configPath() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		probe := filepath.Join(dir, ".clacklet_write_test")
		if f, err := os.Create(probe); err == nil {
			f.Close()
			os.Remove(probe)
			return filepath.Join(dir, "config.json")
		}
	}
	if dir, err := os.UserConfigDir(); err == nil {
		dir = filepath.Join(dir, "clacklet")
		if os.MkdirAll(dir, 0o755) == nil {
			return filepath.Join(dir, "config.json")
		}
	}
	return "config.json"
}

func LoadConfig(path string) *ConfigStore {
	s := &ConfigStore{path: path, cfg: DefaultConfig()}
	data, err := readConfigFile(path)
	switch {
	case err == nil:
		if cfg, perr := parseConfig(data); perr == nil {
			s.cfg = cfg
			if cfg.Version != probeVersion(data) {
				_ = s.save() // upgrade the file in place
			}
		} else {
			_ = os.WriteFile(path+".bozuk", data, 0o644)
			_ = s.save()
		}
	case errors.Is(err, os.ErrNotExist):
		_ = s.save()
	default:
		// The file exists but cannot be read (locked by sync or antivirus
		// software, no permission). Run with defaults, but never overwrite
		// the user's file blindly: see Update.
		s.loadErr = err
	}
	return s
}

// readConfigFile retries briefly, because sync tools and antivirus scanners
// can hold the file for a moment right after login.
func readConfigFile(path string) ([]byte, error) {
	var err error
	for i := 0; i < 3; i++ {
		var data []byte
		if data, err = os.ReadFile(path); err == nil || errors.Is(err, os.ErrNotExist) {
			return data, err
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil, err
}

func probeVersion(data []byte) int {
	var p struct {
		Version int `json:"version"`
	}
	_ = json.Unmarshal(data, &p)
	return p.Version
}

func (s *ConfigStore) Get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// LoadError reports why the config file could not be read at startup, or ""
// if it was read (or created) normally.
func (s *ConfigStore) LoadError() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadErr == nil {
		return ""
	}
	return s.loadErr.Error()
}

// Update replaces the config, keeping the port (a port change only applies
// after a restart, so it is edited in config.json directly). The new config
// only takes effect once it is written to disk, so the overlay never shows
// settings that would be lost on restart.
func (s *ConfigStore) Update(c Config) (Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.Port = s.cfg.Port
	c.Normalize()
	if s.loadErr != nil {
		// The file could not be read at startup. Keep a copy of it before
		// replacing it, and refuse if it is still unreadable.
		old, err := os.ReadFile(s.path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return s.cfg, fmt.Errorf("config dosyası okunamıyor, üzerine yazılmadı: %w", err)
		}
		if err == nil {
			if err := os.WriteFile(s.path+".yedek", old, 0o644); err != nil {
				return s.cfg, fmt.Errorf("config yedeklenemedi, üzerine yazılmadı: %w", err)
			}
		}
	}
	if err := writeConfig(s.path, c); err != nil {
		return s.cfg, err
	}
	s.cfg = c
	s.loadErr = nil
	return c, nil
}

func (s *ConfigStore) save() error { return writeConfig(s.path, s.cfg) }

func writeConfig(path string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("config yazılamadı: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("config yazılamadı: %w", err)
	}
	return nil
}

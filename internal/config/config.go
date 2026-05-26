package config

import (
	"encoding/json"
	"errors"
	"image/color"
	"os"
	"path/filepath"

	"akasheet/internal/filter"
)

const configDirName = "akasheet"
const configFileName = "config.json"

// Hotkeys is the persisted hotkey configuration.
type Hotkeys struct {
	Toggle   string `json:"toggle"`
	Resample string `json:"resample"`
}

// WindowIdentity stores the last target selection.
type WindowIdentity struct {
	Title string `json:"title"`
	Class string `json:"class"`
}

// Config is the persisted user configuration.
type Config struct {
	Enabled         bool                   `json:"enabled"`
	LastWindow      WindowIdentity         `json:"last_window"`
	SampleColor     color.NRGBA            `json:"sample_color"`
	Thresholds      filter.Thresholds      `json:"thresholds"`
	ReplacementMode filter.ReplacementMode `json:"replacement_mode"`
	Hotkeys         Hotkeys                `json:"hotkeys"`
	LastCaptureMode string                 `json:"last_capture_mode"`
}

// Default returns the default configuration used for first launch and recovery.
func Default() Config {
	return Config{
		Enabled:     true,
		SampleColor: color.NRGBA{R: 255, G: 0, B: 0, A: 255},
		Thresholds: filter.Thresholds{
			HueDegrees:     18,
			SaturationDiff: 0.30,
			ValueDiff:      0.30,
		},
		ReplacementMode: filter.ReplacementWhite,
		Hotkeys: Hotkeys{
			Toggle:   "Ctrl+Alt+R",
			Resample: "Ctrl+Alt+S",
		},
		LastCaptureMode: "window",
	}
}

// Storage resolves the config path and performs persistence.
type Storage struct {
	baseDir string
}

// NewStorage returns storage rooted at the provided directory or %AppData%.
func NewStorage(baseDir string) (Storage, error) {
	if baseDir == "" {
		baseDir = os.Getenv("AppData")
	}
	if baseDir == "" {
		return Storage{}, errors.New("AppData is not set")
	}
	return Storage{baseDir: filepath.Join(baseDir, configDirName)}, nil
}

func (s Storage) path() string {
	return filepath.Join(s.baseDir, configFileName)
}

// Load reads and normalizes the configuration, returning defaults if no file exists.
func (s Storage) Load() (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(s.path())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), nil
	}
	cfg.Thresholds = cfg.Thresholds.Normalize()
	if cfg.ReplacementMode == "" {
		cfg.ReplacementMode = filter.ReplacementWhite
	}
	if cfg.Hotkeys.Toggle == "" {
		cfg.Hotkeys.Toggle = Default().Hotkeys.Toggle
	}
	if cfg.Hotkeys.Resample == "" {
		cfg.Hotkeys.Resample = Default().Hotkeys.Resample
	}
	if cfg.SampleColor.A == 0 {
		cfg.SampleColor.A = 255
	}
	if cfg.LastCaptureMode == "" {
		cfg.LastCaptureMode = "window"
	}
	return cfg, nil
}

// Save persists the given configuration.
func (s Storage) Save(cfg Config) error {
	cfg.Thresholds = cfg.Thresholds.Normalize()
	if err := os.MkdirAll(s.baseDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(), data, 0o644)
}

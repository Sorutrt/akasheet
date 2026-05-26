//go:build windows

package win

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"runtime"
	"time"

	"akasheet/internal/config"
	"akasheet/internal/core"
)

type App struct {
	store      config.Storage
	cfg        config.Config
	tracker    *Tracker
	capturer   *Capturer
	picker     *Picker
	overlay    *OverlayWindow
	controller *core.Controller
	hotkeys    *Hotkeys
	targetID   core.WindowID
}

func NewApp() (*App, error) {
	if err := enableDPIAwareness(); err != nil {
		return nil, err
	}
	store, err := config.NewStorage("")
	if err != nil {
		return nil, err
	}
	cfg, err := store.Load()
	if err != nil {
		return nil, err
	}
	tracker := NewTracker()
	capturer := NewCapturer()
	overlay, err := NewOverlayWindow()
	if err != nil {
		return nil, err
	}
	controller := core.NewController(&captureProxy{base: capturer, overlay: overlay}, overlay, nil, core.Settings{
		Enabled:         cfg.Enabled,
		SampleColor:     cfg.SampleColor,
		Thresholds:      cfg.Thresholds,
		ReplacementMode: cfg.ReplacementMode,
	})
	return &App{
		store:      store,
		cfg:        cfg,
		tracker:    tracker,
		capturer:   capturer,
		picker:     NewPicker(tracker),
		overlay:    overlay,
		controller: controller,
		hotkeys:    NewHotkeys(),
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer a.overlay.Close()
	defer a.hotkeys.Close()

	fmt.Println("Move the cursor over the target reader window and left-click to select it.")
	fmt.Println("Hotkeys: Ctrl+Alt+R toggle filter, Ctrl+Alt+S resample color under cursor, Ctrl+C exit.")
	if err := a.hotkeys.RegisterToggle(func() {
		if err := a.toggleEnabled(); err != nil {
			fmt.Printf("toggle error: %v\n", err)
		}
	}); err != nil {
		return err
	}
	if err := a.hotkeys.RegisterResample(func() {
		if err := a.resampleColor(ctx); err != nil {
			fmt.Printf("resample error: %v\n", err)
		}
	}); err != nil {
		return err
	}

	target, err := a.picker.Pick(ctx)
	if err != nil {
		return err
	}
	a.controller.SetTarget(target)
	a.targetID = target.ID
	a.cfg.LastWindow = config.WindowIdentity{Title: target.Title, Class: target.ClassName}
	if err := a.store.Save(a.cfg); err != nil {
		return err
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			a.hotkeys.Pump()
			mode, err := a.controller.Refresh(ctx, a.tracker)
			if err != nil {
				return err
			}
			if mode != "" && a.cfg.LastCaptureMode != string(mode) {
				a.cfg.LastCaptureMode = string(mode)
				fmt.Printf("capture mode: %s\n", mode)
				a.logTargetBounds(ctx)
				if err := a.store.Save(a.cfg); err != nil {
					return err
				}
			}
		}
	}
}

func (a *App) toggleEnabled() error {
	a.cfg.Enabled = !a.cfg.Enabled
	a.controller.SetSettings(core.Settings{
		Enabled:         a.cfg.Enabled,
		SampleColor:     a.cfg.SampleColor,
		Thresholds:      a.cfg.Thresholds,
		ReplacementMode: a.cfg.ReplacementMode,
	})
	fmt.Printf("toggle: enabled=%v\n", a.cfg.Enabled)
	return a.store.Save(a.cfg)
}

func (a *App) resampleColor(ctx context.Context) error {
	restore := false
	if a.cfg.Enabled {
		if err := a.overlay.Hide(); err != nil {
			return err
		}
		restore = true
		time.Sleep(20 * time.Millisecond)
	}
	sampled, err := a.capturer.SampleColor(ctx)
	if restore {
		if showErr := a.overlay.Show(); showErr != nil && err == nil {
			err = showErr
		}
	}
	if err != nil {
		return err
	}
	a.cfg.SampleColor = sampled
	a.controller.SetSettings(core.Settings{
		Enabled:         a.cfg.Enabled,
		SampleColor:     a.cfg.SampleColor,
		Thresholds:      a.cfg.Thresholds,
		ReplacementMode: a.cfg.ReplacementMode,
	})
	fmt.Printf("resample: rgb=(%d,%d,%d)\n", sampled.R, sampled.G, sampled.B)
	return a.store.Save(a.cfg)
}

func (a *App) logTargetBounds(ctx context.Context) {
	if a.targetID == 0 {
		return
	}
	target, err := a.tracker.Snapshot(ctx, a.targetID)
	if err != nil {
		fmt.Printf("target bounds error: %v\n", err)
		return
	}
	fmt.Printf("target bounds: %dx%d @ (%d,%d)\n", target.Bounds.Width(), target.Bounds.Height(), target.Bounds.Left, target.Bounds.Top)
}

type captureProxy struct {
	base    *Capturer
	overlay *OverlayWindow
}

func (c *captureProxy) CaptureWindow(ctx context.Context, target core.WindowState) (image.Image, error) {
	return c.base.CaptureWindow(ctx, target)
}

func (c *captureProxy) CaptureDisplay(ctx context.Context, target core.WindowState) (image.Image, error) {
	if !c.overlay.ExcludedFromCapture() {
		if err := c.overlay.Hide(); err != nil {
			return nil, err
		}
		defer c.overlay.Show()
		time.Sleep(20 * time.Millisecond)
	}
	return c.base.CaptureDisplay(ctx, target)
}

func (c *captureProxy) SampleColor(ctx context.Context) (color.NRGBA, error) {
	return c.base.SampleColor(ctx)
}

package core

import (
	"context"
	"errors"
	"image"
	"image/color"

	"akasheet/internal/filter"
)

// Controller wires together capture, filtering, and overlay display.
type Controller struct {
	capture    CaptureSource
	overlay    OverlaySurface
	tray       TrayController
	matcher    filter.Matcher
	thresholds filter.Thresholds
	mode       filter.ReplacementMode
	target     WindowState
	enabled    bool
	state      RenderState
}

func NewController(capture CaptureSource, overlay OverlaySurface, tray TrayController, settings Settings) *Controller {
	return &Controller{
		capture:    capture,
		overlay:    overlay,
		tray:       tray,
		matcher:    filter.NewMatcher(settings.SampleColor, settings.Thresholds),
		thresholds: settings.Thresholds.Normalize(),
		mode:       settings.ReplacementMode,
		enabled:    settings.Enabled,
		state:      RenderStateIdle,
	}
}

func (c *Controller) SetSettings(settings Settings) {
	c.enabled = settings.Enabled
	c.thresholds = settings.Thresholds.Normalize()
	c.matcher = filter.NewMatcher(settings.SampleColor, c.thresholds)
	c.mode = settings.ReplacementMode
}

func (c *Controller) SetTarget(target WindowState) {
	c.target = target
	if target.ID == 0 {
		c.state = RenderStateIdle
		return
	}
	c.state = RenderStateTargetSelected
}

func (c *Controller) State() RenderState {
	return c.state
}

func (c *Controller) Refresh(ctx context.Context, tracker WindowTracker) (CaptureMode, error) {
	if !c.enabled {
		c.state = RenderStateHidden
		if err := c.overlay.Hide(); err != nil {
			return "", err
		}
		return "", c.updateTray()
	}
	if c.target.ID == 0 {
		c.state = RenderStateIdle
		if err := c.overlay.Hide(); err != nil {
			return "", err
		}
		return "", c.updateTray()
	}

	target, err := tracker.Snapshot(ctx, c.target.ID)
	if err != nil {
		return "", err
	}
	c.target = target

	bounds, visible := OverlayBounds(target)
	if !visible {
		c.state = RenderStateHidden
		if err := c.overlay.Hide(); err != nil {
			return "", err
		}
		return "", c.updateTray()
	}
	if err := c.overlay.SetBounds(bounds); err != nil {
		return "", err
	}

	captured, err := c.captureWithFallback(ctx, target)
	if err != nil {
		return "", err
	}
	output := filter.Apply(captured.Image, c.matcher, c.mode)
	if err := c.overlay.Draw(output); err != nil {
		return "", err
	}
	if err := c.overlay.Show(); err != nil {
		return "", err
	}
	if captured.Mode == CaptureModeFullscreen {
		c.state = RenderStateCaptureFallback
	} else {
		c.state = RenderStateTargetSelected
	}
	return captured.Mode, c.updateTray()
}

func (c *Controller) Resample(ctx context.Context) error {
	sampled, err := c.capture.SampleColor(ctx)
	if err != nil {
		return err
	}
	c.matcher = filter.NewMatcher(sampled, c.thresholds)
	return nil
}

func (c *Controller) captureWithFallback(ctx context.Context, target WindowState) (CaptureResult, error) {
	frame, err := c.capture.CaptureWindow(ctx, target)
	if err == nil && !looksBlank(frame) {
		return CaptureResult{Image: frame, Mode: CaptureModeWindow}, nil
	}
	display, fallbackErr := c.capture.CaptureDisplay(ctx, target)
	if fallbackErr == nil {
		cropped, cropErr := cropToTarget(display, target.Bounds)
		if cropErr != nil {
			return CaptureResult{}, cropErr
		}
		return CaptureResult{Image: cropped, Mode: CaptureModeFullscreen}, nil
	}
	return CaptureResult{}, errors.Join(err, fallbackErr)
}

func looksBlank(src image.Image) bool {
	bounds := src.Bounds()
	if bounds.Empty() {
		return true
	}
	ref := color.NRGBAModel.Convert(src.At(bounds.Min.X, bounds.Min.Y)).(color.NRGBA)
	if !isNeutral(ref) {
		return false
	}
	sampleStepX := max(1, bounds.Dx()/8)
	sampleStepY := max(1, bounds.Dy()/8)
	for y := bounds.Min.Y; y < bounds.Max.Y; y += sampleStepY {
		for x := bounds.Min.X; x < bounds.Max.X; x += sampleStepX {
			current := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			if current != ref {
				return false
			}
		}
	}
	last := color.NRGBAModel.Convert(src.At(bounds.Max.X-1, bounds.Max.Y-1)).(color.NRGBA)
	return last == ref
}

func isNeutral(c color.NRGBA) bool {
	const tolerance = 2
	return absDiff(c.R, c.G) <= tolerance && absDiff(c.G, c.B) <= tolerance
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func cropToTarget(src image.Image, bounds Rect) (image.Image, error) {
	rect := bounds.ImageRect()
	if rect.Empty() {
		return nil, errors.New("empty target bounds")
	}
	dst := image.NewNRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	srcBounds := src.Bounds()
	for y := 0; y < rect.Dy(); y++ {
		for x := 0; x < rect.Dx(); x++ {
			sx := rect.Min.X + x
			sy := rect.Min.Y + y
			if sx < srcBounds.Min.X || sx >= srcBounds.Max.X || sy < srcBounds.Min.Y || sy >= srcBounds.Max.Y {
				continue
			}
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst, nil
}

func (c *Controller) updateTray() error {
	if c.tray == nil {
		return nil
	}
	return c.tray.UpdateState(c.state)
}

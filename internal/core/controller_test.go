package core

import (
	"context"
	"image"
	"image/color"
	"testing"

	"akasheet/internal/filter"
)

func TestControllerRefreshWindowCapture(t *testing.T) {
	capture := &fakeCapture{
		windowImage: solidImage(color.NRGBA{R: 255, G: 0, B: 0, A: 255}, 2, 2),
	}
	overlay := &fakeOverlay{}
	tray := &fakeTray{}
	controller := NewController(capture, overlay, tray, Settings{
		Enabled:         true,
		SampleColor:     color.NRGBA{R: 255, G: 0, B: 0, A: 255},
		Thresholds:      filter.Thresholds{HueDegrees: 10, SaturationDiff: 0.3, ValueDiff: 0.3},
		ReplacementMode: filter.ReplacementBlack,
	})
	controller.SetTarget(WindowState{ID: 1})

	mode, err := controller.Refresh(context.Background(), fakeTracker{
		state: WindowState{ID: 1, Visible: true, Bounds: Rect{Left: 0, Top: 0, Right: 2, Bottom: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if mode != CaptureModeWindow {
		t.Fatalf("expected window capture, got %q", mode)
	}
	if !overlay.shown {
		t.Fatal("expected overlay to be shown")
	}
	if got := overlay.drawn.(*image.NRGBA).NRGBAAt(0, 0); got != (color.NRGBA{R: 0, G: 0, B: 0, A: 255}) {
		t.Fatalf("unexpected filtered pixel: %#v", got)
	}
	if tray.state != RenderStateTargetSelected {
		t.Fatalf("unexpected tray state: %q", tray.state)
	}
}

func TestControllerRefreshFallbackCapture(t *testing.T) {
	fullscreen := solidImage(color.NRGBA{R: 255, G: 0, B: 0, A: 255}, 4, 4)
	capture := &fakeCapture{
		windowImage:  solidImage(color.NRGBA{R: 0, G: 0, B: 0, A: 255}, 4, 4),
		displayImage: fullscreen,
	}
	overlay := &fakeOverlay{}
	controller := NewController(capture, overlay, nil, Settings{
		Enabled:         true,
		SampleColor:     color.NRGBA{R: 255, G: 0, B: 0, A: 255},
		Thresholds:      filter.Thresholds{HueDegrees: 10, SaturationDiff: 0.3, ValueDiff: 0.3},
		ReplacementMode: filter.ReplacementWhite,
	})
	controller.SetTarget(WindowState{ID: 2})

	mode, err := controller.Refresh(context.Background(), fakeTracker{
		state: WindowState{ID: 2, Visible: true, Bounds: Rect{Left: 1, Top: 1, Right: 3, Bottom: 3}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if mode != CaptureModeFullscreen {
		t.Fatalf("expected fullscreen fallback, got %q", mode)
	}
	if controller.State() != RenderStateCaptureFallback {
		t.Fatalf("unexpected state: %q", controller.State())
	}
}

func TestLooksBlank(t *testing.T) {
	if !looksBlank(solidImage(color.NRGBA{R: 0, G: 0, B: 0, A: 255}, 3, 3)) {
		t.Fatal("expected solid black image to be detected as blank")
	}
	if !looksBlank(solidImage(color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 3, 3)) {
		t.Fatal("expected solid white image to be detected as blank")
	}
	if looksBlank(solidImage(color.NRGBA{R: 255, G: 0, B: 0, A: 255}, 3, 3)) {
		t.Fatal("expected solid red image not to be detected as blank")
	}
	img := solidImage(color.NRGBA{R: 0, G: 0, B: 0, A: 255}, 3, 3)
	img.SetNRGBA(1, 1, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	if looksBlank(img) {
		t.Fatal("expected mixed image not to be detected as blank")
	}
}

func TestCropToTargetClampsOutOfBounds(t *testing.T) {
	src := solidImage(color.NRGBA{R: 10, G: 20, B: 30, A: 255}, 2, 2)
	cropped, err := cropToTarget(src, Rect{Left: -1, Top: -1, Right: 2, Bottom: 2})
	if err != nil {
		t.Fatal(err)
	}
	out := cropped.(*image.NRGBA)
	if out.Bounds().Dx() != 3 || out.Bounds().Dy() != 3 {
		t.Fatalf("unexpected crop size: %v", out.Bounds())
	}
	if got := out.NRGBAAt(1, 1); got != (color.NRGBA{R: 10, G: 20, B: 30, A: 255}) {
		t.Fatalf("expected in-bounds pixel to survive crop: %#v", got)
	}
	if got := out.NRGBAAt(0, 0); got.A != 0 {
		t.Fatalf("expected out-of-bounds area to stay transparent: %#v", got)
	}
}

func TestControllerRefreshHiddenWhenDisabledOrMinimized(t *testing.T) {
	overlay := &fakeOverlay{}
	controller := NewController(&fakeCapture{}, overlay, nil, Settings{})
	controller.SetTarget(WindowState{ID: 1})
	controller.SetSettings(Settings{Enabled: false})

	if _, err := controller.Refresh(context.Background(), fakeTracker{}); err != nil {
		t.Fatal(err)
	}
	if !overlay.hidden {
		t.Fatal("expected overlay to hide when disabled")
	}

	controller.SetSettings(Settings{Enabled: true, SampleColor: color.NRGBA{R: 255, A: 255}, Thresholds: filter.Thresholds{HueDegrees: 10}})
	if _, err := controller.Refresh(context.Background(), fakeTracker{
		state: WindowState{ID: 1, Visible: true, Minimized: true, Bounds: Rect{Left: 0, Top: 0, Right: 10, Bottom: 10}},
	}); err != nil {
		t.Fatal(err)
	}
	if controller.State() != RenderStateHidden {
		t.Fatalf("expected hidden state, got %q", controller.State())
	}
}

type fakeCapture struct {
	windowImage  image.Image
	displayImage image.Image
	windowErr    error
	displayErr   error
	sampledColor color.NRGBA
}

func (f *fakeCapture) CaptureWindow(context.Context, WindowState) (image.Image, error) {
	if f.windowErr != nil {
		return nil, f.windowErr
	}
	return f.windowImage, nil
}

func (f *fakeCapture) CaptureDisplay(context.Context, WindowState) (image.Image, error) {
	if f.displayErr != nil {
		return nil, f.displayErr
	}
	return f.displayImage, nil
}

func (f *fakeCapture) SampleColor(context.Context) (color.NRGBA, error) {
	return f.sampledColor, nil
}

type fakeOverlay struct {
	bounds Rect
	drawn  image.Image
	shown  bool
	hidden bool
}

func (f *fakeOverlay) SetBounds(bounds Rect) error {
	f.bounds = bounds
	return nil
}

func (f *fakeOverlay) Draw(img image.Image) error {
	f.drawn = img
	return nil
}

func (f *fakeOverlay) Show() error {
	f.shown = true
	f.hidden = false
	return nil
}

func (f *fakeOverlay) Hide() error {
	f.hidden = true
	f.shown = false
	return nil
}

type fakeTray struct {
	state RenderState
}

func (f *fakeTray) UpdateState(state RenderState) error {
	f.state = state
	return nil
}

type fakeTracker struct {
	state WindowState
	err   error
}

func (f fakeTracker) Snapshot(context.Context, WindowID) (WindowState, error) {
	return f.state, f.err
}

func solidImage(c color.NRGBA, w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

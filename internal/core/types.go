package core

import (
	"context"
	"image"
	"image/color"

	"akasheet/internal/filter"
)

// WindowID identifies a selected target window.
type WindowID uintptr

// Rect tracks geometry in screen coordinates.
type Rect struct {
	Left   int
	Top    int
	Right  int
	Bottom int
}

func (r Rect) Empty() bool {
	return r.Right <= r.Left || r.Bottom <= r.Top
}

func (r Rect) Width() int {
	return r.Right - r.Left
}

func (r Rect) Height() int {
	return r.Bottom - r.Top
}

func (r Rect) ImageRect() image.Rectangle {
	return image.Rect(r.Left, r.Top, r.Right, r.Bottom)
}

// WindowState is the minimal state required for overlay decisions.
type WindowState struct {
	ID        WindowID
	Bounds    Rect
	Visible   bool
	Minimized bool
	Title     string
	ClassName string
}

// CaptureMode describes which path was used to capture the source image.
type CaptureMode string

const (
	CaptureModeWindow     CaptureMode = "window"
	CaptureModeFullscreen CaptureMode = "fullscreen-fallback"
)

// RenderState is the externally visible controller state.
type RenderState string

const (
	RenderStateIdle            RenderState = "idle"
	RenderStateTargetSelected  RenderState = "target-selected"
	RenderStateHidden          RenderState = "hidden"
	RenderStateCaptureFallback RenderState = "capture-fallback"
)

// CaptureResult returns the captured image and the mode that produced it.
type CaptureResult struct {
	Image image.Image
	Mode  CaptureMode
}

// CaptureSource obtains frames for a target window.
type CaptureSource interface {
	CaptureWindow(ctx context.Context, target WindowState) (image.Image, error)
	CaptureDisplay(ctx context.Context, target WindowState) (image.Image, error)
	SampleColor(ctx context.Context) (color.NRGBA, error)
}

// OverlaySurface manages the click-through overlay.
type OverlaySurface interface {
	SetBounds(Rect) error
	Draw(image.Image) error
	Show() error
	Hide() error
}

// WindowPicker selects a target window interactively.
type WindowPicker interface {
	Pick(ctx context.Context) (WindowState, error)
}

// WindowTracker observes the current target window.
type WindowTracker interface {
	Snapshot(ctx context.Context, target WindowID) (WindowState, error)
}

// TrayController owns user-facing commands from the tray.
type TrayController interface {
	UpdateState(RenderState) error
}

// HotkeyManager registers global hotkeys.
type HotkeyManager interface {
	RegisterToggle(handler func()) error
	RegisterResample(handler func()) error
}

// Settings stores user-editable filter parameters.
type Settings struct {
	Enabled         bool
	SampleColor     color.NRGBA
	Thresholds      filter.Thresholds
	ReplacementMode filter.ReplacementMode
}

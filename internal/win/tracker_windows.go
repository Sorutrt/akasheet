//go:build windows

package win

import (
	"context"
	"fmt"
	"unsafe"

	"akasheet/internal/core"
)

type Tracker struct{}

func NewTracker() *Tracker {
	return &Tracker{}
}

func (t *Tracker) Snapshot(_ context.Context, target core.WindowID) (core.WindowState, error) {
	handle := hwnd(target)
	r, err := frameBounds(handle)
	if err != nil {
		return core.WindowState{}, err
	}
	visible, _, _ := procIsWindowVisible.Call(uintptr(handle))
	minimized, _, _ := procIsIconic.Call(uintptr(handle))
	return core.WindowState{
		ID:        target,
		Bounds:    core.Rect{Left: int(r.Left), Top: int(r.Top), Right: int(r.Right), Bottom: int(r.Bottom)},
		Visible:   boolResult(visible),
		Minimized: boolResult(minimized),
		Title:     windowText(handle),
		ClassName: className(handle),
	}, nil
}

func frameBounds(handle hwnd) (rect, error) {
	if bounds, err := extendedFrameBounds(handle); err == nil {
		return bounds, nil
	}
	var fallback rect
	if ret, _, err := procGetWindowRect.Call(uintptr(handle), uintptr(unsafe.Pointer(&fallback))); ret == 0 {
		return rect{}, fmt.Errorf("GetWindowRect: %w", err)
	}
	return fallback, nil
}

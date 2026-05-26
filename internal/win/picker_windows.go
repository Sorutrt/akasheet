//go:build windows

package win

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unsafe"

	"akasheet/internal/core"
)

type Picker struct {
	tracker *Tracker
}

func NewPicker(tracker *Tracker) *Picker {
	return &Picker{tracker: tracker}
}

// Pick waits for the user to left-click the target window while the cursor is in crosshair mode.
func (p *Picker) Pick(ctx context.Context) (core.WindowState, error) {
	cursor, _, err := procLoadCursorW.Call(0, uintptr(idcCross))
	if cursor == 0 {
		return core.WindowState{}, fmt.Errorf("LoadCursorW: %w", err)
	}

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	wasDown := false

	for {
		select {
		case <-ctx.Done():
			return core.WindowState{}, ctx.Err()
		case <-ticker.C:
			procSetCursor.Call(cursor)
			down := keyDown(vkLButton)
			if down == wasDown {
				continue
			}
			wasDown = down
			if !down {
				continue
			}
			var pt point
			if ret, _, callErr := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); ret == 0 {
				return core.WindowState{}, fmt.Errorf("GetCursorPos: %w", callErr)
			}
			handle, _, _ := procWindowFromPoint.Call(*(*uintptr)(unsafe.Pointer(&pt)))
			if handle == 0 {
				return core.WindowState{}, errors.New("WindowFromPoint returned null")
			}
			if root, _, _ := procGetAncestor.Call(handle, gaRoot); root != 0 {
				handle = root
			}
			return p.tracker.Snapshot(ctx, core.WindowID(handle))
		}
	}
}

func keyDown(vk int) bool {
	ret, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return ret&0x8000 != 0
}

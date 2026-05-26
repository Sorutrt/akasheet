//go:build windows

package win

import (
	"fmt"
	"unsafe"
)

const (
	hotkeyToggleID   = 1
	hotkeyResampleID = 2
)

type Hotkeys struct {
	toggle   func()
	resample func()
}

func NewHotkeys() *Hotkeys {
	return &Hotkeys{}
}

func (h *Hotkeys) RegisterToggle(handler func()) error {
	if ret, _, err := procRegisterHotKey.Call(0, hotkeyToggleID, modControl|modAlt, vkR); ret == 0 {
		return fmt.Errorf("RegisterHotKey toggle: %w", err)
	}
	h.toggle = handler
	return nil
}

func (h *Hotkeys) RegisterResample(handler func()) error {
	if ret, _, err := procRegisterHotKey.Call(0, hotkeyResampleID, modControl|modAlt, vkS); ret == 0 {
		return fmt.Errorf("RegisterHotKey resample: %w", err)
	}
	h.resample = handler
	return nil
}

func (h *Hotkeys) Pump() {
	var message msg
	for {
		ret, _, _ := procPeekMessageW.Call(
			uintptr(unsafe.Pointer(&message)),
			0,
			0,
			0,
			pmRemove,
		)
		if ret == 0 {
			return
		}
		if message.Message == wmHotkey {
			switch message.WParam {
			case hotkeyToggleID:
				if h.toggle != nil {
					h.toggle()
				}
			case hotkeyResampleID:
				if h.resample != nil {
					h.resample()
				}
			}
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&message)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&message)))
	}
}

func (h *Hotkeys) Close() {
	procUnregisterHotKey.Call(0, hotkeyToggleID)
	procUnregisterHotKey.Call(0, hotkeyResampleID)
}

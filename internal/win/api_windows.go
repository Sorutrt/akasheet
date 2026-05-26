//go:build windows

package win

import (
	"syscall"
	"unsafe"
)

const (
	wsExLayered     = 0x00080000
	wsExTransparent = 0x00000020
	wsExToolWindow  = 0x00000080
	wsExTopmost     = 0x00000008
	wsExNoActivate  = 0x08000000
	wsPopup         = 0x80000000

	cwUseDefault = ^uintptr(0x7fffffff - 1)

	swHide           = 0
	swShownoactivate = 4

	ulwAlpha                  = 0x00000002
	acSrcAlpha                = 0x01
	dibRGBColors              = 0
	biRGB                     = 0
	srccopy                   = 0x00CC0020
	pmRemove                  = 0x0001
	wmHotkey                  = 0x0312
	wmNCHitTest               = 0x0084
	wmMouseActivate           = 0x0021
	modAlt                    = 0x0001
	modControl                = 0x0002
	wdaNone                   = 0x00000000
	wdaExcludeFromCapture     = 0x00000011
	dwmwaExtendedFrameBounds  = 9
	processPerMonitorDPIAware = 2

	idcCross      = 32515
	vkLButton     = 0x01
	vkR           = 0x52
	vkS           = 0x53
	vkControl     = 0x11
	vkMenu        = 0x12
	gaRoot        = 2
	htTransparent = -1
	maNoActivate  = 3
)

type hwnd uintptr
type hdc uintptr
type hbitmap uintptr
type hcursor uintptr
type hinstance uintptr
type hmenu uintptr
type hicon uintptr
type hgdobj uintptr

type point struct {
	X int32
	Y int32
}

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type size struct {
	CX int32
	CY int32
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type rgbQuad struct {
	Blue     byte
	Green    byte
	Red      byte
	Reserved byte
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]rgbQuad
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   hinstance
	Icon       hicon
	Cursor     hcursor
	Background hgdobj
	MenuName   *uint16
	ClassName  *uint16
	IconSm     hicon
}

type msg struct {
	HWnd    hwnd
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	shcore   = syscall.NewLazyDLL("shcore.dll")

	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procGetAsyncKeyState              = user32.NewProc("GetAsyncKeyState")
	procGetClassNameW                 = user32.NewProc("GetClassNameW")
	procGetAncestor                   = user32.NewProc("GetAncestor")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procGetDC                         = user32.NewProc("GetDC")
	procGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	procGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	procGetWindowRect                 = user32.NewProc("GetWindowRect")
	procGetWindowTextW                = user32.NewProc("GetWindowTextW")
	procIsIconic                      = user32.NewProc("IsIconic")
	procIsWindowVisible               = user32.NewProc("IsWindowVisible")
	procLoadCursorW                   = user32.NewProc("LoadCursorW")
	procPeekMessageW                  = user32.NewProc("PeekMessageW")
	procRegisterHotKey                = user32.NewProc("RegisterHotKey")
	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procReleaseDC                     = user32.NewProc("ReleaseDC")
	procSetCursor                     = user32.NewProc("SetCursor")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetWindowDisplayAffinity      = user32.NewProc("SetWindowDisplayAffinity")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procUnregisterHotKey              = user32.NewProc("UnregisterHotKey")
	procUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	procWindowFromPoint               = user32.NewProc("WindowFromPoint")

	procBitBlt                 = gdi32.NewProc("BitBlt")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procGetDIBits              = gdi32.NewProc("GetDIBits")
	procGetPixel               = gdi32.NewProc("GetPixel")
	procPrintWindow            = user32.NewProc("PrintWindow")
	procSelectObject           = gdi32.NewProc("SelectObject")

	procDwmGetWindowAttribute  = dwmapi.NewProc("DwmGetWindowAttribute")
	procGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	procSetProcessDpiAwareness = shcore.NewProc("SetProcessDpiAwareness")
)

func utf16Ptr(s string) *uint16 {
	ptr, _ := syscall.UTF16PtrFromString(s)
	return ptr
}

func moduleHandle() (hinstance, error) {
	handle, _, err := procGetModuleHandleW.Call(0)
	if handle == 0 {
		return 0, err
	}
	return hinstance(handle), nil
}

func boolResult(ret uintptr) bool {
	return ret != 0
}

func windowText(handle hwnd) string {
	buf := make([]uint16, 256)
	procGetWindowTextW.Call(uintptr(handle), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func className(handle hwnd) string {
	buf := make([]uint16, 256)
	procGetClassNameW.Call(uintptr(handle), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func enableDPIAwareness() error {
	const dpiAwarenessContextPerMonitorAwareV2 = ^uintptr(3)
	if ret, _, _ := procSetProcessDpiAwarenessContext.Call(dpiAwarenessContextPerMonitorAwareV2); ret != 0 {
		return nil
	}
	if ret, _, _ := procSetProcessDpiAwareness.Call(processPerMonitorDPIAware); ret == 0 {
		return nil
	}
	if ret, _, _ := procSetProcessDPIAware.Call(); ret != 0 {
		return nil
	}
	// Best effort only. On some systems the process awareness is already fixed by the host.
	return nil
}

func extendedFrameBounds(handle hwnd) (rect, error) {
	var bounds rect
	ret, _, err := procDwmGetWindowAttribute.Call(
		uintptr(handle),
		dwmwaExtendedFrameBounds,
		uintptr(unsafe.Pointer(&bounds)),
		unsafe.Sizeof(bounds),
	)
	if ret != 0 {
		return rect{}, err
	}
	return bounds, nil
}

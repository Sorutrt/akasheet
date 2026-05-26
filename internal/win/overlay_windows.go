//go:build windows

package win

import (
	"fmt"
	"image"
	"image/color"
	"sync"
	"syscall"
	"unsafe"

	"akasheet/internal/core"
)

type OverlayWindow struct {
	handle              hwnd
	mu                  sync.Mutex
	bounds              core.Rect
	excludedFromCapture bool
}

func NewOverlayWindow() (*OverlayWindow, error) {
	instance, err := moduleHandle()
	if err != nil {
		return nil, err
	}
	className := utf16Ptr("AkaSheetOverlayWindow")
	wndProc := syscall.NewCallback(func(handle uintptr, msg uint32, wParam, lParam uintptr) uintptr {
		switch msg {
		case wmNCHitTest:
			return ^uintptr(0)
		case wmMouseActivate:
			return maNoActivate
		}
		ret, _, _ := procDefWindowProcW.Call(handle, uintptr(msg), wParam, lParam)
		return ret
	})
	cls := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   wndProc,
		Instance:  instance,
		ClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&cls)))

	handle, _, err := procCreateWindowExW.Call(
		wsExLayered|wsExTransparent|wsExToolWindow|wsExTopmost|wsExNoActivate,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("AkaSheet Overlay"))),
		wsPopup,
		cwUseDefault,
		cwUseDefault,
		0,
		0,
		0,
		0,
		uintptr(instance),
		0,
	)
	if handle == 0 {
		return nil, fmt.Errorf("CreateWindowExW: %w", err)
	}
	window := &OverlayWindow{handle: hwnd(handle)}
	window.excludedFromCapture = window.setDisplayAffinity(wdaExcludeFromCapture)
	return window, nil
}

func (o *OverlayWindow) SetBounds(bounds core.Rect) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.bounds = bounds
	return nil
}

func (o *OverlayWindow) Draw(img image.Image) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil
	}

	screenDC, _, err := procGetDC.Call(0)
	if screenDC == 0 {
		return fmt.Errorf("GetDC(screen): %w", err)
	}
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, err := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	defer procDeleteDC.Call(memDC)

	var pixels unsafe.Pointer
	info := bitmapInfo{
		Header: bitmapInfoHeader{
			Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			Width:       int32(width),
			Height:      -int32(height),
			Planes:      1,
			BitCount:    32,
			Compression: biRGB,
		},
	}
	bitmap, _, err := procCreateDIBSection.Call(screenDC, uintptr(unsafe.Pointer(&info)), dibRGBColors, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bitmap == 0 {
		return fmt.Errorf("CreateDIBSection: %w", err)
	}
	defer procDeleteObject.Call(bitmap)

	old, _, _ := procSelectObject.Call(memDC, bitmap)
	defer procSelectObject.Call(memDC, old)

	buf := unsafe.Slice((*byte)(pixels), width*height*4)
	writeImageBGRA(buf, img)

	dstPos := point{X: int32(o.bounds.Left), Y: int32(o.bounds.Top)}
	srcPos := point{}
	winSize := size{CX: int32(width), CY: int32(height)}
	blend := blendFunction{SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}

	if ret, _, callErr := procUpdateLayeredWindow.Call(
		uintptr(o.handle),
		screenDC,
		uintptr(unsafe.Pointer(&dstPos)),
		uintptr(unsafe.Pointer(&winSize)),
		memDC,
		uintptr(unsafe.Pointer(&srcPos)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	); ret == 0 {
		return fmt.Errorf("UpdateLayeredWindow: %w", callErr)
	}
	return nil
}

func (o *OverlayWindow) Show() error {
	ret, _, err := procShowWindow.Call(uintptr(o.handle), swShownoactivate)
	if ret == 0 && err != syscall.Errno(0) {
		return fmt.Errorf("ShowWindow: %w", err)
	}
	return nil
}

func (o *OverlayWindow) Hide() error {
	ret, _, err := procShowWindow.Call(uintptr(o.handle), swHide)
	if ret == 0 && err != syscall.Errno(0) {
		return fmt.Errorf("ShowWindow hide: %w", err)
	}
	return nil
}

func (o *OverlayWindow) Close() {
	if o.handle != 0 {
		o.setDisplayAffinity(wdaNone)
		procDestroyWindow.Call(uintptr(o.handle))
	}
}

func (o *OverlayWindow) ExcludedFromCapture() bool {
	return o.excludedFromCapture
}

func (o *OverlayWindow) setDisplayAffinity(affinity uintptr) bool {
	if o.handle == 0 {
		return false
	}
	ret, _, _ := procSetWindowDisplayAffinity.Call(uintptr(o.handle), affinity)
	return ret != 0
}

func writeImageBGRA(dst []byte, img image.Image) {
	index := 0
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			nrgba := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			a := nrgba.A
			r := byte(uint16(nrgba.R) * uint16(a) / 255)
			g := byte(uint16(nrgba.G) * uint16(a) / 255)
			b := byte(uint16(nrgba.B) * uint16(a) / 255)
			dst[index+0] = b
			dst[index+1] = g
			dst[index+2] = r
			dst[index+3] = a
			index += 4
		}
	}
}

//go:build windows

package win

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"unsafe"

	"akasheet/internal/core"
)

type Capturer struct{}

func NewCapturer() *Capturer {
	return &Capturer{}
}

func (c *Capturer) CaptureWindow(_ context.Context, target core.WindowState) (image.Image, error) {
	handle := hwnd(target.ID)
	width := target.Bounds.Width()
	height := target.Bounds.Height()
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid target bounds: %#v", target.Bounds)
	}

	windowDC, _, err := procGetDC.Call(uintptr(handle))
	if windowDC == 0 {
		return nil, fmt.Errorf("GetDC: %w", err)
	}
	defer procReleaseDC.Call(uintptr(handle), windowDC)

	memDC, _, err := procCreateCompatibleDC.Call(windowDC)
	if memDC == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	defer procDeleteDC.Call(memDC)

	bitmap, _, err := procCreateCompatibleBitmap.Call(windowDC, uintptr(width), uintptr(height))
	if bitmap == 0 {
		return nil, fmt.Errorf("CreateCompatibleBitmap: %w", err)
	}
	defer procDeleteObject.Call(bitmap)

	old, _, _ := procSelectObject.Call(memDC, bitmap)
	defer procSelectObject.Call(memDC, old)

	if ok, _, _ := procPrintWindow.Call(uintptr(handle), memDC, 0); ok == 0 {
		if blt, _, bltErr := procBitBlt.Call(memDC, 0, 0, uintptr(width), uintptr(height), windowDC, 0, 0, srccopy); blt == 0 {
			return nil, fmt.Errorf("PrintWindow/BitBlt failed: %w", bltErr)
		}
	}

	return bitmapToImage(hdc(memDC), hbitmap(bitmap), width, height)
}

func (c *Capturer) CaptureDisplay(_ context.Context, _ core.WindowState) (image.Image, error) {
	screenDC, _, err := procGetDC.Call(0)
	if screenDC == 0 {
		return nil, fmt.Errorf("GetDC(screen): %w", err)
	}
	defer procReleaseDC.Call(0, screenDC)

	width, _, _ := procGetSystemMetrics.Call(0)
	height, _, _ := procGetSystemMetrics.Call(1)
	memDC, _, err := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	defer procDeleteDC.Call(memDC)

	bitmap, _, err := procCreateCompatibleBitmap.Call(screenDC, width, height)
	if bitmap == 0 {
		return nil, fmt.Errorf("CreateCompatibleBitmap: %w", err)
	}
	defer procDeleteObject.Call(bitmap)

	old, _, _ := procSelectObject.Call(memDC, bitmap)
	defer procSelectObject.Call(memDC, old)

	if blt, _, bltErr := procBitBlt.Call(memDC, 0, 0, width, height, screenDC, 0, 0, srccopy); blt == 0 {
		return nil, fmt.Errorf("BitBlt(screen): %w", bltErr)
	}
	return bitmapToImage(hdc(memDC), hbitmap(bitmap), int(width), int(height))
}

func (c *Capturer) SampleColor(_ context.Context) (color.NRGBA, error) {
	var pt point
	if ret, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); ret == 0 {
		return color.NRGBA{}, fmt.Errorf("GetCursorPos: %w", err)
	}
	screenDC, _, err := procGetDC.Call(0)
	if screenDC == 0 {
		return color.NRGBA{}, fmt.Errorf("GetDC(screen): %w", err)
	}
	defer procReleaseDC.Call(0, screenDC)

	value, _, _ := procGetPixel.Call(screenDC, uintptr(pt.X), uintptr(pt.Y))
	return color.NRGBA{
		R: byte(value & 0xff),
		G: byte((value >> 8) & 0xff),
		B: byte((value >> 16) & 0xff),
		A: 255,
	}, nil
}

func bitmapToImage(dc hdc, bitmap hbitmap, width, height int) (image.Image, error) {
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
	buf := make([]byte, width*height*4)
	ret, _, err := procGetDIBits.Call(uintptr(dc), uintptr(bitmap), 0, uintptr(height), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&info)), dibRGBColors)
	if ret == 0 {
		return nil, fmt.Errorf("GetDIBits: %w", err)
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(buf); i += 4 {
		img.Pix[i+0] = buf[i+2]
		img.Pix[i+1] = buf[i+1]
		img.Pix[i+2] = buf[i+0]
		img.Pix[i+3] = 255
	}
	return img, nil
}

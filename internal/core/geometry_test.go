package core

import "testing"

func TestOverlayBounds(t *testing.T) {
	state := WindowState{
		Visible: true,
		Bounds:  Rect{Left: 10, Top: 20, Right: 50, Bottom: 80},
	}

	bounds, ok := OverlayBounds(state)
	if !ok {
		t.Fatal("expected overlay to be visible")
	}
	if bounds.Width() != 40 || bounds.Height() != 60 {
		t.Fatalf("unexpected bounds: %#v", bounds)
	}
}

func TestOverlayBoundsHidden(t *testing.T) {
	for _, tc := range []WindowState{
		{Visible: false, Bounds: Rect{Left: 0, Top: 0, Right: 10, Bottom: 10}},
		{Visible: true, Minimized: true, Bounds: Rect{Left: 0, Top: 0, Right: 10, Bottom: 10}},
		{Visible: true, Bounds: Rect{}},
	} {
		if _, ok := OverlayBounds(tc); ok {
			t.Fatalf("expected hidden overlay for %#v", tc)
		}
	}
}

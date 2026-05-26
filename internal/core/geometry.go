package core

// OverlayBounds returns the bounds that the overlay should use for the target window.
func OverlayBounds(target WindowState) (Rect, bool) {
	if !target.Visible || target.Minimized || target.Bounds.Empty() {
		return Rect{}, false
	}
	return target.Bounds, true
}

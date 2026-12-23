package render

import "math"

// DrawGlyph draws a crisp vector glyph centered at (cx, cy) with height h and stroke radius sr.
func (c *Canvas) DrawGlyph(ch string, cx, cy, h, sr float64, col RGBA) {
	w := h * 0.68
	hw := w * 0.5
	hh := h * 0.5

	switch ch {
	case "A":
		c.FillCapsule(cx, cy-hh, cx-hw, cy+hh, sr, col)
		c.FillCapsule(cx, cy-hh, cx+hw, cy+hh, sr, col)
		c.FillCapsule(cx-hw*0.58, cy+hh*0.26, cx+hw*0.58, cy+hh*0.26, sr*0.92, col)
	case "B":
		xL := cx - hw*0.78
		xR := cx + hw*0.42
		c.FillCapsule(xL, cy-hh, xL, cy+hh, sr, col)
		// Top bar & bottom bar & middle bar
		c.FillCapsule(xL, cy-hh, xR*0.92+cx*0.08, cy-hh, sr, col)
		c.FillCapsule(xL, cy-hh*0.04, xR, cy-hh*0.04, sr, col)
		c.FillCapsule(xL, cy+hh, xR, cy+hh, sr, col)
		// Top bowl arc
		drawArc(c, xR*0.92+cx*0.08, cy-hh*0.52, hh*0.48, -math.Pi/2, math.Pi/2, sr, col)
		// Bottom bowl arc
		drawArc(c, xR, cy+hh*0.48, hh*0.52, -math.Pi/2, math.Pi/2, sr, col)
	case "X":
		c.FillCapsule(cx-hw*0.86, cy-hh, cx+hw*0.86, cy+hh, sr, col)
		c.FillCapsule(cx+hw*0.86, cy-hh, cx-hw*0.86, cy+hh, sr, col)
	case "Y":
		c.FillCapsule(cx-hw*0.92, cy-hh, cx, cy+hh*0.04, sr, col)
		c.FillCapsule(cx+hw*0.92, cy-hh, cx, cy+hh*0.04, sr, col)
		c.FillCapsule(cx, cy+hh*0.04, cx, cy+hh, sr, col)
	case "L":
		c.FillCapsule(cx-hw*0.65, cy-hh, cx-hw*0.65, cy+hh, sr, col)
		c.FillCapsule(cx-hw*0.65, cy+hh, cx+hw*0.75, cy+hh, sr, col)
	case "R":
		xL := cx - hw*0.72
		xMid := cx + hw*0.28
		c.FillCapsule(xL, cy-hh, xL, cy+hh, sr, col)
		c.FillCapsule(xL, cy-hh, xMid, cy-hh, sr, col)
		c.FillCapsule(xL, cy, xMid, cy, sr, col)
		drawArc(c, xMid, cy-hh*0.5, hh*0.5, -math.Pi/2, math.Pi/2, sr, col)
		c.FillCapsule(xMid*0.65+xL*0.35, cy+hh*0.05, cx+hw*0.82, cy+hh, sr, col)
	case "T":
		c.FillCapsule(cx-hw*0.9, cy-hh, cx+hw*0.9, cy-hh, sr, col)
		c.FillCapsule(cx, cy-hh, cx, cy+hh, sr, col)
	case "3":
		c.FillCapsule(cx-hw*0.6, cy-hh, cx+hw*0.3, cy-hh, sr, col)
		drawArc(c, cx+hw*0.22, cy-hh*0.5, hh*0.5, -math.Pi/2, math.Pi/2, sr, col)
		c.FillCapsule(cx-hw*0.25, cy, cx+hw*0.28, cy, sr, col)
		drawArc(c, cx+hw*0.25, cy+hh*0.5, hh*0.5, -math.Pi/2, math.Pi/2, sr, col)
		c.FillCapsule(cx-hw*0.6, cy+hh, cx+hw*0.28, cy+hh, sr, col)
	case "U": // Up arrow
		c.FillCapsule(cx, cy+hh, cx, cy-hh*0.7, sr, col)
		c.FillCapsule(cx, cy-hh, cx-hw*0.85, cy-hh*0.1, sr, col)
		c.FillCapsule(cx, cy-hh, cx+hw*0.85, cy-hh*0.1, sr, col)
	case "D": // Down arrow
		c.FillCapsule(cx, cy-hh, cx, cy+hh*0.7, sr, col)
		c.FillCapsule(cx, cy+hh, cx-hw*0.85, cy+hh*0.1, sr, col)
		c.FillCapsule(cx, cy+hh, cx+hw*0.85, cy+hh*0.1, sr, col)
	case "V":
		c.FillCapsule(cx-hw*0.85, cy-hh, cx, cy+hh, sr, col)
		c.FillCapsule(cx+hw*0.85, cy-hh, cx, cy+hh, sr, col)
	case "W":
		c.FillCapsule(cx-hw, cy-hh, cx-hw*0.48, cy+hh, sr, col)
		c.FillCapsule(cx-hw*0.48, cy+hh, cx, cy-hh*0.15, sr, col)
		c.FillCapsule(cx, cy-hh*0.15, cx+hw*0.48, cy+hh, sr, col)
		c.FillCapsule(cx+hw*0.48, cy+hh, cx+hw, cy-hh, sr, col)
	case "M":
		c.FillCapsule(cx-hw*0.9, cy+hh, cx-hw*0.9, cy-hh, sr, col)
		c.FillCapsule(cx-hw*0.9, cy-hh, cx, cy+hh*0.25, sr, col)
		c.FillCapsule(cx, cy+hh*0.25, cx+hw*0.9, cy-hh, sr, col)
		c.FillCapsule(cx+hw*0.9, cy-hh, cx+hw*0.9, cy+hh, sr, col)
	case "N":
		c.FillCapsule(cx-hw*0.75, cy+hh, cx-hw*0.75, cy-hh, sr, col)
		c.FillCapsule(cx-hw*0.75, cy-hh, cx+hw*0.75, cy+hh, sr, col)
		c.FillCapsule(cx+hw*0.75, cy+hh, cx+hw*0.75, cy-hh, sr, col)
	case "LEFT":
		c.FillCapsule(cx+hw*0.85, cy, cx-hw*0.6, cy, sr, col)
		c.FillCapsule(cx-hw*0.85, cy, cx-hw*0.05, cy-hh*0.8, sr, col)
		c.FillCapsule(cx-hw*0.85, cy, cx-hw*0.05, cy+hh*0.8, sr, col)
	case "RIGHT":
		c.FillCapsule(cx-hw*0.85, cy, cx+hw*0.6, cy, sr, col)
		c.FillCapsule(cx+hw*0.85, cy, cx+hw*0.05, cy-hh*0.8, sr, col)
		c.FillCapsule(cx+hw*0.85, cy, cx+hw*0.05, cy+hh*0.8, sr, col)
	}
}

// DrawLabel draws a short 1-2 char label (e.g. "A", "LB", "LT", "L3", "U", "D", "L", "R") centered at (cx, cy).
func (c *Canvas) DrawLabel(label string, cx, cy, h, sr float64, col RGBA) {
	switch label {
	case "U", "D":
		c.DrawGlyph(label, cx, cy, h, sr, col)
	case "L":
		c.DrawGlyph("LEFT", cx, cy, h, sr, col)
	case "R":
		c.DrawGlyph("RIGHT", cx, cy, h, sr, col)
	default:
		if len(label) == 1 {
			c.DrawGlyph(label, cx, cy, h, sr, col)
			return
		}
		// 2-character label (LB, RB, LT, RT, L3, R3, VW, MN)
		gap := h * 0.44
		c.DrawGlyph(label[0:1], cx-gap, cy, h*0.86, sr*0.92, col)
		c.DrawGlyph(label[1:2], cx+gap, cy, h*0.86, sr*0.92, col)
	}
}

func drawArc(c *Canvas, cx, cy, r, a0, a1, sr float64, col RGBA) {
	const segs = 10
	prevX := cx + math.Cos(a0)*r
	prevY := cy + math.Sin(a0)*r
	for i := 1; i <= segs; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(segs)
		nx := cx + math.Cos(a)*r
		ny := cy + math.Sin(a)*r
		c.FillCapsule(prevX, prevY, nx, ny, sr, col)
		prevX, prevY = nx, ny
	}
}

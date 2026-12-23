package render

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// RGBA represents an unpremultiplied color (0..255 each).
type RGBA struct {
	R, G, B, A uint8
}

// Canvas stores premultiplied BGRA pixels directly compatible with Win32 UpdateLayeredWindow.
type Canvas struct {
	W, H int
	Pix  []byte // len = W * H * 4, premultiplied [B, G, R, A]
}

func NewCanvas(w, h int) *Canvas {
	return &Canvas{
		W:   w,
		H:   h,
		Pix: make([]byte, w*h*4),
	}
}

func (c *Canvas) Clear() {
	clear(c.Pix)
}

func (c *Canvas) CopyFrom(src *Canvas) {
	copy(c.Pix, src.Pix)
}

// BlendPixel blends an unpremultiplied color with coverage cov in [0, 1] onto (x, y) using Porter-Duff Over.
func (c *Canvas) BlendPixel(x, y int, col RGBA, cov float64) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H || cov <= 0 || col.A == 0 {
		return
	}
	if cov > 1 {
		cov = 1
	}
	sa := (float64(col.A) / 255.0) * cov
	if sa <= 0.0005 {
		return
	}
	idx := (y*c.W + x) * 4

	sr := (float64(col.R) / 255.0) * sa
	sg := (float64(col.G) / 255.0) * sa
	sb := (float64(col.B) / 255.0) * sa

	invSa := 1.0 - sa
	db := float64(c.Pix[idx+0]) / 255.0
	dg := float64(c.Pix[idx+1]) / 255.0
	dr := float64(c.Pix[idx+2]) / 255.0
	da := float64(c.Pix[idx+3]) / 255.0

	ob := sb + db*invSa
	og := sg + dg*invSa
	or := sr + dr*invSa
	oa := sa + da*invSa

	c.Pix[idx+0] = clampByte(ob * 255.0)
	c.Pix[idx+1] = clampByte(og * 255.0)
	c.Pix[idx+2] = clampByte(or * 255.0)
	c.Pix[idx+3] = clampByte(oa * 255.0)
}

// ScaleAlpha multiplies the entire canvas's premultiplied pixels by factor in [0, 1].
func (c *Canvas) ScaleAlpha(factor float64) {
	if factor >= 0.999 {
		return
	}
	if factor <= 0 {
		c.Clear()
		return
	}
	for i := 0; i < len(c.Pix); i += 4 {
		c.Pix[i+0] = clampByte(float64(c.Pix[i+0]) * factor)
		c.Pix[i+1] = clampByte(float64(c.Pix[i+1]) * factor)
		c.Pix[i+2] = clampByte(float64(c.Pix[i+2]) * factor)
		c.Pix[i+3] = clampByte(float64(c.Pix[i+3]) * factor)
	}
}

// ToNRGBA converts premultiplied BGRA to Go's standard NRGBA image for PNG preview export.
func (c *Canvas) ToNRGBA() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, c.W, c.H))
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			idx := (y*c.W + x) * 4
			pb := c.Pix[idx+0]
			pg := c.Pix[idx+1]
			pr := c.Pix[idx+2]
			pa := c.Pix[idx+3]
			if pa == 0 {
				continue
			}
			af := float64(pa) / 255.0
			r := clampByte(float64(pr) / af)
			g := clampByte(float64(pg) / af)
			b := clampByte(float64(pb) / af)
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: pa})
		}
	}
	return img
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// FillCircle draws an anti-aliased filled circle using analytical SDF.
func (c *Canvas) FillCircle(cx, cy, r float64, col RGBA) {
	if r <= 0 || col.A == 0 {
		return
	}
	x0 := max(0, int(math.Floor(cx-r-1.5)))
	x1 := min(c.W-1, int(math.Ceil(cx+r+1.5)))
	y0 := max(0, int(math.Floor(cy-r-1.5)))
	y1 := min(c.H-1, int(math.Ceil(cy+r+1.5)))

	for y := y0; y <= y1; y++ {
		dy := (float64(y) + 0.5) - cy
		for x := x0; x <= x1; x++ {
			dx := (float64(x) + 0.5) - cx
			d := math.Hypot(dx, dy) - r
			if d < 0.75 {
				cov := clamp01(0.5 - d)
				if cov > 0 {
					c.BlendPixel(x, y, col, cov)
				}
			}
		}
	}
}

// FillRadialGlow draws a soft radial glow (e.g. button highlight halo).
func (c *Canvas) FillRadialGlow(cx, cy, rInner, rOuter float64, col RGBA) {
	if rOuter <= 0 || col.A == 0 {
		return
	}
	x0 := max(0, int(math.Floor(cx-rOuter-1)))
	x1 := min(c.W-1, int(math.Ceil(cx+rOuter+1)))
	y0 := max(0, int(math.Floor(cy-rOuter-1)))
	y1 := min(c.H-1, int(math.Ceil(cy+rOuter+1)))

	span := rOuter - rInner
	if span < 1 {
		span = 1
	}
	for y := y0; y <= y1; y++ {
		dy := (float64(y) + 0.5) - cy
		for x := x0; x <= x1; x++ {
			dx := (float64(x) + 0.5) - cx
			dist := math.Hypot(dx, dy)
			if dist < rOuter {
				t := clamp01((dist - rInner) / span)
				// Smooth cubic falloff
				cov := (1 - t) * (1 - t)
				c.BlendPixel(x, y, col, cov)
			}
		}
	}
}

// StrokeCircle draws an anti-aliased ring centered at (cx, cy) with radius r and stroke thickness w.
func (c *Canvas) StrokeCircle(cx, cy, r, w float64, col RGBA) {
	if r <= 0 || w <= 0 || col.A == 0 {
		return
	}
	halfW := w * 0.5
	outer := r + halfW + 1.5
	x0 := max(0, int(math.Floor(cx-outer)))
	x1 := min(c.W-1, int(math.Ceil(cx+outer)))
	y0 := max(0, int(math.Floor(cy-outer)))
	y1 := min(c.H-1, int(math.Ceil(cy+outer)))

	for y := y0; y <= y1; y++ {
		dy := (float64(y) + 0.5) - cy
		for x := x0; x <= x1; x++ {
			dx := (float64(x) + 0.5) - cx
			d := math.Abs(math.Hypot(dx, dy)-r) - halfW
			if d < 0.75 {
				cov := clamp01(0.5 - d)
				if cov > 0 {
					c.BlendPixel(x, y, col, cov)
				}
			}
		}
	}
}

// FillRoundedRect draws an anti-aliased rounded rectangle [x, x+w] x [y, y+h] with corner radius rad.
func (c *Canvas) FillRoundedRect(x, y, w, h, rad float64, col RGBA) {
	if w <= 0 || h <= 0 || col.A == 0 {
		return
	}
	if rad > w*0.5 {
		rad = w * 0.5
	}
	if rad > h*0.5 {
		rad = h * 0.5
	}
	cx := x + w*0.5
	cy := y + h*0.5
	bx := w*0.5 - rad
	by := h*0.5 - rad

	x0 := max(0, int(math.Floor(x-1.5)))
	x1 := min(c.W-1, int(math.Ceil(x+w+1.5)))
	y0 := max(0, int(math.Floor(y-1.5)))
	y1 := min(c.H-1, int(math.Ceil(y+h+1.5)))

	for py := y0; py <= y1; py++ {
		dy := math.Abs((float64(py)+0.5)-cy) - by
		for px := x0; px <= x1; px++ {
			dx := math.Abs((float64(px)+0.5)-cx) - bx
			ox := math.Max(dx, 0)
			oy := math.Max(dy, 0)
			outside := math.Hypot(ox, oy)
			inside := math.Min(math.Max(dx, dy), 0)
			sdf := outside + inside - rad
			if sdf < 0.75 {
				cov := clamp01(0.5 - sdf)
				if cov > 0 {
					c.BlendPixel(px, py, col, cov)
				}
			}
		}
	}
}

// StrokeRoundedRect draws an anti-aliased rounded rectangle outline.
func (c *Canvas) StrokeRoundedRect(x, y, w, h, rad, strokeW float64, col RGBA) {
	if w <= 0 || h <= 0 || strokeW <= 0 || col.A == 0 {
		return
	}
	if rad > w*0.5 {
		rad = w * 0.5
	}
	if rad > h*0.5 {
		rad = h * 0.5
	}
	cx := x + w*0.5
	cy := y + h*0.5
	bx := w*0.5 - rad
	by := h*0.5 - rad
	halfS := strokeW * 0.5

	pad := halfS + 1.5
	x0 := max(0, int(math.Floor(x-pad)))
	x1 := min(c.W-1, int(math.Ceil(x+w+pad)))
	y0 := max(0, int(math.Floor(y-pad)))
	y1 := min(c.H-1, int(math.Ceil(y+h+pad)))

	for py := y0; py <= y1; py++ {
		dy := math.Abs((float64(py)+0.5)-cy) - by
		for px := x0; px <= x1; px++ {
			dx := math.Abs((float64(px)+0.5)-cx) - bx
			ox := math.Max(dx, 0)
			oy := math.Max(dy, 0)
			sdf := math.Hypot(ox, oy) + math.Min(math.Max(dx, dy), 0) - rad
			d := math.Abs(sdf) - halfS
			if d < 0.75 {
				cov := clamp01(0.5 - d)
				if cov > 0 {
					c.BlendPixel(px, py, col, cov)
				}
			}
		}
	}
}

// FillCapsule draws an anti-aliased line segment with rounded ends (thickness = 2*r).
func (c *Canvas) FillCapsule(ax, ay, bx, by, r float64, col RGBA) {
	if r <= 0 || col.A == 0 {
		return
	}
	minX := math.Min(ax, bx) - r - 1.5
	maxX := math.Max(ax, bx) + r + 1.5
	minY := math.Min(ay, by) - r - 1.5
	maxY := math.Max(ay, by) + r + 1.5

	x0 := max(0, int(math.Floor(minX)))
	x1 := min(c.W-1, int(math.Ceil(maxX)))
	y0 := max(0, int(math.Floor(minY)))
	y1 := min(c.H-1, int(math.Ceil(maxY)))

	abx := bx - ax
	aby := by - ay
	abLenSq := abx*abx + aby*aby

	for py := y0; py <= y1; py++ {
		fpy := float64(py) + 0.5
		for px := x0; px <= x1; px++ {
			fpx := float64(px) + 0.5
			var dist float64
			if abLenSq < 1e-9 {
				dist = math.Hypot(fpx-ax, fpy-ay)
			} else {
				t := ((fpx-ax)*abx + (fpy-ay)*aby) / abLenSq
				t = clamp01(t)
				cx := ax + t*abx
				cy := ay + t*aby
				dist = math.Hypot(fpx-cx, fpy-cy)
			}
			d := dist - r
			if d < 0.75 {
				cov := clamp01(0.5 - d)
				if cov > 0 {
					c.BlendPixel(px, py, col, cov)
				}
			}
		}
	}
}

// Pt represents a 2D point in float64 coordinates.
type Pt struct {
	X, Y float64
}

// CubicBezier samples a cubic Bézier curve into steps segments (excluding p0).
func CubicBezier(p0, p1, p2, p3 Pt, steps int) []Pt {
	pts := make([]Pt, 0, steps)
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		u := 1.0 - t
		tt := t * t
		uu := u * u
		uuu := uu * u
		ttt := tt * t
		x := uuu*p0.X + 3*uu*t*p1.X + 3*u*tt*p2.X + ttt*p3.X
		y := uuu*p0.Y + 3*uu*t*p1.Y + 3*u*tt*p2.Y + ttt*p3.Y
		pts = append(pts, Pt{X: x, Y: y})
	}
	return pts
}

// FillPolygonAA fills a closed polygon using 4x4 supersampled scanline rasterization.
// Optional clipMinY allows vertical fill clipping (e.g., for analog LT/RT trigger meters).
func (c *Canvas) FillPolygonAA(poly []Pt, col RGBA, clipMinY float64) {
	if len(poly) < 3 || col.A == 0 {
		return
	}
	minX, maxX := poly[0].X, poly[0].X
	minY, maxY := poly[0].Y, poly[0].Y
	for _, p := range poly[1:] {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	if clipMinY > minY {
		minY = clipMinY
	}
	y0 := max(0, int(math.Floor(minY)))
	y1 := min(c.H-1, int(math.Ceil(maxY)))
	x0 := max(0, int(math.Floor(minX)))
	x1 := min(c.W-1, int(math.Ceil(maxX)))
	if y0 > y1 || x0 > x1 {
		return
	}

	const ss = 4
	rowWidth := x1 - x0 + 1
	counts := make([]int, rowWidth)
	xs := make([]float64, 0, 16)
	n := len(poly)

	for py := y0; py <= y1; py++ {
		clear(counts)
		for sy := 0; sy < ss; sy++ {
			sampleY := float64(py) + (float64(sy)+0.5)/float64(ss)
			if sampleY < clipMinY {
				continue
			}
			xs = xs[:0]
			for i := 0; i < n; i++ {
				a := poly[i]
				b := poly[(i+1)%n]
				if (a.Y <= sampleY && b.Y > sampleY) || (b.Y <= sampleY && a.Y > sampleY) {
					t := (sampleY - a.Y) / (b.Y - a.Y)
					xs = append(xs, a.X+t*(b.X-a.X))
				}
			}
			if len(xs) < 2 {
				continue
			}
			sort.Float64s(xs)
			for i := 0; i+1 < len(xs); i += 2 {
				lx := xs[i]
				rx := xs[i+1]
				if rx < float64(x0) || lx > float64(x1+1) {
					continue
				}
				startPX := max(x0, int(math.Floor(lx)))
				endPX := min(x1, int(math.Floor(rx)))
				for px := startPX; px <= endPX; px++ {
					for sx := 0; sx < ss; sx++ {
						sampleX := float64(px) + (float64(sx)+0.5)/float64(ss)
						if sampleX >= lx && sampleX <= rx {
							counts[px-x0]++
						}
					}
				}
			}
		}
		for i, cnt := range counts {
			if cnt > 0 {
				c.BlendPixel(x0+i, py, col, float64(cnt)/float64(ss*ss))
			}
		}
	}
}

// StrokePolygon draws a seamless single-pass anti-aliased closed polyline outline (no vertex overlap artifacts).
func (c *Canvas) StrokePolygon(poly []Pt, r float64, col RGBA) {
	n := len(poly)
	if n < 2 || r <= 0 || col.A == 0 {
		return
	}
	minX, maxX := poly[0].X, poly[0].X
	minY, maxY := poly[0].Y, poly[0].Y
	for _, p := range poly[1:] {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	pad := r + 1.5
	x0 := max(0, int(math.Floor(minX-pad)))
	x1 := min(c.W-1, int(math.Ceil(maxX+pad)))
	y0 := max(0, int(math.Floor(minY-pad)))
	y1 := min(c.H-1, int(math.Ceil(maxY+pad)))

	type seg struct {
		ax, ay, abx, aby, lenSq float64
		minX, maxX, minY, maxY  float64
	}
	segs := make([]seg, n)
	for i := 0; i < n; i++ {
		a := poly[i]
		b := poly[(i+1)%n]
		abx := b.X - a.X
		aby := b.Y - a.Y
		segs[i] = seg{
			ax: a.X, ay: a.Y, abx: abx, aby: aby, lenSq: abx*abx + aby*aby,
			minX: math.Min(a.X, b.X) - pad, maxX: math.Max(a.X, b.X) + pad,
			minY: math.Min(a.Y, b.Y) - pad, maxY: math.Max(a.Y, b.Y) + pad,
		}
	}

	maxDistSq := (r + 1.0) * (r + 1.0)
	for py := y0; py <= y1; py++ {
		fpy := float64(py) + 0.5
		for px := x0; px <= x1; px++ {
			fpx := float64(px) + 0.5
			bestSq := maxDistSq + 1.0
			for i := range segs {
				s := &segs[i]
				if fpx < s.minX || fpx > s.maxX || fpy < s.minY || fpy > s.maxY {
					continue
				}
				var dx, dy float64
				if s.lenSq < 1e-9 {
					dx = fpx - s.ax
					dy = fpy - s.ay
				} else {
					t := ((fpx-s.ax)*s.abx + (fpy-s.ay)*s.aby) / s.lenSq
					if t < 0 {
						t = 0
					} else if t > 1 {
						t = 1
					}
					dx = fpx - (s.ax + t*s.abx)
					dy = fpy - (s.ay + t*s.aby)
				}
				dSq := dx*dx + dy*dy
				if dSq < bestSq {
					bestSq = dSq
				}
			}
			if bestSq < maxDistSq {
				d := math.Sqrt(bestSq) - r
				if d < 0.75 {
					cov := clamp01(0.5 - d)
					if cov > 0 {
						c.BlendPixel(px, py, col, cov)
					}
				}
			}
		}
	}
}

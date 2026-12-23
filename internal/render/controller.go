package render

import (
	"math"
	"time"

	"xbox-overlay/internal/model"
)

const (
	BaseWidth        = 360.0
	BaseHeight       = 264.0
	BaseHistoryExtra = 44.0
)

type Palette struct {
	Shadow        RGBA
	ShellFill     RGBA
	ShellRim      RGBA
	TopNotch      RGBA
	TriggerBg     RGBA
	TriggerBorder RGBA
	TriggerFill   RGBA
	BumperBg      RGBA
	BumperActive  RGBA
	WellBg        RGBA
	WellRim       RGBA
	StickCap      RGBA
	StickInner    RGBA
	StickActive   RGBA
	DPadBg        RGBA
	DPadActive    RGBA
	SmallBtnBg    RGBA
	SmallBtnIcon  RGBA
	SmallBtnAct   RGBA
	DotInactive   RGBA
	DotActive     RGBA
	FaceBtnBg     RGBA
	AccentA       RGBA
	AccentB       RGBA
	AccentX       RGBA
	AccentY       RGBA
	GuideIdle     RGBA
	GuideActive   RGBA
	HistoryBg     RGBA
}

func PaletteFor(theme model.ThemeID) Palette {
	switch theme {
	case model.ThemeDark:
		return Palette{
			Shadow:        RGBA{0, 0, 0, 95},
			ShellFill:     RGBA{34, 37, 43, 250},
			ShellRim:      RGBA{82, 88, 98, 220},
			TopNotch:      RGBA{18, 20, 24, 255},
			TriggerBg:     RGBA{28, 30, 36, 235},
			TriggerBorder: RGBA{95, 102, 114, 220},
			TriggerFill:   RGBA{56, 211, 126, 255},
			BumperBg:      RGBA{26, 28, 34, 255},
			BumperActive:  RGBA{56, 211, 126, 255},
			WellBg:        RGBA{14, 16, 20, 255},
			WellRim:       RGBA{62, 68, 78, 220},
			StickCap:      RGBA{58, 63, 72, 255},
			StickInner:    RGBA{44, 48, 56, 255},
			StickActive:   RGBA{56, 211, 126, 255},
			DPadBg:        RGBA{16, 18, 22, 255},
			DPadActive:    RGBA{238, 244, 250, 255},
			SmallBtnBg:    RGBA{18, 20, 25, 255},
			SmallBtnIcon:  RGBA{155, 162, 174, 230},
			SmallBtnAct:   RGBA{56, 211, 126, 255},
			DotInactive:   RGBA{90, 96, 108, 170},
			DotActive:     RGBA{56, 211, 126, 255},
			FaceBtnBg:     RGBA{16, 18, 22, 255},
			AccentA:       RGBA{46, 213, 115, 255},
			AccentB:       RGBA{255, 71, 87, 255},
			AccentX:       RGBA{46, 163, 255, 255},
			AccentY:       RGBA{255, 208, 43, 255},
			GuideIdle:     RGBA{55, 60, 70, 210},
			GuideActive:   RGBA{46, 213, 115, 255},
			HistoryBg:     RGBA{18, 20, 25, 205},
		}
	case model.ThemeGlass:
		return Palette{
			Shadow:        RGBA{0, 0, 0, 50},
			ShellFill:     RGBA{20, 24, 30, 145},
			ShellRim:      RGBA{255, 255, 255, 190},
			TopNotch:      RGBA{12, 14, 18, 175},
			TriggerBg:     RGBA{20, 24, 30, 145},
			TriggerBorder: RGBA{255, 255, 255, 185},
			TriggerFill:   RGBA{0, 229, 255, 245},
			BumperBg:      RGBA{18, 22, 28, 175},
			BumperActive:  RGBA{0, 229, 255, 250},
			WellBg:        RGBA{10, 12, 16, 190},
			WellRim:       RGBA{255, 255, 255, 160},
			StickCap:      RGBA{230, 238, 248, 220},
			StickInner:    RGBA{200, 212, 225, 200},
			StickActive:   RGBA{0, 229, 255, 255},
			DPadBg:        RGBA{14, 16, 22, 205},
			DPadActive:    RGBA{0, 229, 255, 255},
			SmallBtnBg:    RGBA{14, 16, 22, 205},
			SmallBtnIcon:  RGBA{220, 230, 240, 210},
			SmallBtnAct:   RGBA{0, 229, 255, 255},
			DotInactive:   RGBA{200, 210, 220, 130},
			DotActive:     RGBA{0, 229, 255, 255},
			FaceBtnBg:     RGBA{14, 16, 22, 215},
			AccentA:       RGBA{46, 224, 120, 255},
			AccentB:       RGBA{255, 76, 92, 255},
			AccentX:       RGBA{52, 168, 255, 255},
			AccentY:       RGBA{255, 212, 46, 255},
			GuideIdle:     RGBA{180, 195, 210, 160},
			GuideActive:   RGBA{46, 224, 120, 255},
			HistoryBg:     RGBA{14, 18, 24, 170},
		}
	default: // ThemeWhite — faithful to Gamepad Viewer's classic Xbox One (White)
		return Palette{
			Shadow:        RGBA{0, 0, 0, 72},
			ShellFill:     RGBA{248, 249, 251, 255},
			ShellRim:      RGBA{28, 30, 34, 155},
			TopNotch:      RGBA{20, 21, 24, 255},
			TriggerBg:     RGBA{24, 26, 30, 245},
			TriggerBorder: RGBA{245, 247, 250, 175},
			TriggerFill:   RGBA{255, 255, 255, 255},
			BumperBg:      RGBA{22, 24, 28, 255},
			BumperActive:  RGBA{0, 194, 255, 255},
			WellBg:        RGBA{18, 19, 22, 255},
			WellRim:       RGBA{12, 13, 15, 255},
			StickCap:      RGBA{244, 246, 249, 255},
			StickInner:    RGBA{226, 230, 236, 255},
			StickActive:   RGBA{0, 194, 255, 255},
			DPadBg:        RGBA{20, 22, 26, 255},
			DPadActive:    RGBA{0, 194, 255, 255},
			SmallBtnBg:    RGBA{22, 24, 28, 255},
			SmallBtnIcon:  RGBA{190, 196, 206, 220},
			SmallBtnAct:   RGBA{0, 194, 255, 255},
			DotInactive:   RGBA{40, 44, 50, 170},
			DotActive:     RGBA{18, 184, 86, 255},
			FaceBtnBg:     RGBA{20, 22, 26, 255},
			AccentA:       RGBA{42, 204, 102, 255},
			AccentB:       RGBA{235, 68, 68, 255},
			AccentX:       RGBA{46, 156, 245, 255},
			AccentY:       RGBA{245, 200, 36, 255},
			GuideIdle:     RGBA{68, 72, 80, 195},
			GuideActive:   RGBA{42, 204, 102, 255},
			HistoryBg:     RGBA{20, 22, 26, 210},
		}
	}
}

// Renderer caches the static controller silhouette and composites dynamic inputs rapidly.
type Renderer struct {
	theme       model.ThemeID
	scale       float64
	showHistory bool

	base     *Canvas
	frame    *Canvas
	shell    []Pt
	topNotch []Pt
	lTrig    []Pt
	rTrig    []Pt
	lBumper  []Pt
	rBumper  []Pt

	lTrigMinY, lTrigMaxY float64
}

func NewRenderer(theme model.ThemeID, scale float64, showHistory bool) *Renderer {
	r := &Renderer{}
	r.Configure(theme, scale, showHistory)
	return r
}

func (r *Renderer) Size() (int, int) {
	return r.frame.W, r.frame.H
}

func (r *Renderer) Configure(theme model.ThemeID, scale float64, showHistory bool) {
	if scale < 0.5 {
		scale = 0.5
	}
	if scale > 2.0 {
		scale = 2.0
	}
	r.theme = theme
	r.scale = scale
	r.showHistory = showHistory

	h := BaseHeight
	if showHistory {
		h += BaseHistoryExtra
	}
	wPx := int(math.Round(BaseWidth * scale))
	hPx := int(math.Round(h * scale))

	r.base = NewCanvas(wPx, hPx)
	r.frame = NewCanvas(wPx, hPx)

	r.buildGeometry()
	r.bakeStaticBase()
}

func (r *Renderer) p(x, y float64) Pt {
	return Pt{X: x * r.scale, Y: y * r.scale}
}

func (r *Renderer) buildGeometry() {
	// 1. Symmetrical Xbox One shell contour (left half defined, right half mirrored across X=180).
	leftShell := make([]Pt, 0, 96)
	appendCurve := func(dst *[]Pt, p0, p1, p2, p3 Pt, steps int) {
		pts := CubicBezier(r.p(p0.X, p0.Y), r.p(p1.X, p1.Y), r.p(p2.X, p2.Y), r.p(p3.X, p3.Y), steps)
		*dst = append(*dst, pts...)
	}

	// Start at top center (180, 68) moving counter-clockwise along the left half to bottom center (180, 198).
	leftShell = append(leftShell, r.p(180, 68))
	// Top center -> left shoulder crest
	appendCurve(&leftShell, Pt{180, 68}, Pt{152, 68}, Pt{134, 65}, Pt{112, 66}, 12)
	// Left shoulder outer curve
	appendCurve(&leftShell, Pt{112, 66}, Pt{88, 67}, Pt{66, 78}, Pt{56, 102}, 16)
	// Left outer flank down to grip
	appendCurve(&leftShell, Pt{56, 102}, Pt{44, 134}, Pt{31, 178}, Pt{28, 212}, 18)
	// Rounded bottom-left grip tip
	appendCurve(&leftShell, Pt{28, 212}, Pt{26, 238}, Pt{45, 253}, Pt{66, 244}, 14)
	// Inner grip sweeping up to lower bridge
	appendCurve(&leftShell, Pt{66, 244}, Pt{84, 236}, Pt{100, 212}, Pt{118, 200}, 14)
	// Lower bridge to bottom center
	appendCurve(&leftShell, Pt{118, 200}, Pt{136, 196}, Pt{158, 197}, Pt{180, 197}, 10)

	// Mirror left half to build exact symmetrical right half.
	shell := make([]Pt, 0, len(leftShell)*2)
	shell = append(shell, leftShell...)
	for i := len(leftShell) - 2; i >= 1; i-- {
		pt := leftShell[i]
		shell = append(shell, Pt{X: BaseWidth*r.scale - pt.X, Y: pt.Y})
	}
	r.shell = shell

	// 2. Top-center glossy black bridge/notch (seamlessly joins LB/RB shoulders like real Xbox One).
	notchLeft := make([]Pt, 0, 32)
	notchLeft = append(notchLeft, r.p(180, 67))
	appendCurve(&notchLeft, Pt{180, 67}, Pt{156, 67}, Pt{136, 66}, Pt{120, 68}, 10)
	appendCurve(&notchLeft, Pt{120, 68}, Pt{134, 80}, Pt{146, 96}, Pt{160, 99}, 10)
	appendCurve(&notchLeft, Pt{160, 99}, Pt{168, 100}, Pt{174, 100}, Pt{180, 100}, 6)
	notch := make([]Pt, 0, len(notchLeft)*2)
	notch = append(notch, notchLeft...)
	for i := len(notchLeft) - 2; i >= 1; i-- {
		pt := notchLeft[i]
		notch = append(notch, Pt{X: BaseWidth*r.scale - pt.X, Y: pt.Y})
	}
	r.topNotch = notch

	// 3. Curved LB / RB bumpers hugging the upper shoulders.
	lB := make([]Pt, 0, 40)
	lB = append(lB, r.p(132, 66))
	appendCurve(&lB, Pt{132, 66}, Pt{105, 58}, Pt{77, 63}, Pt{62, 82}, 14)
	appendCurve(&lB, Pt{62, 82}, Pt{59, 86}, Pt{62, 91}, Pt{67, 89}, 6)
	appendCurve(&lB, Pt{67, 89}, Pt{82, 74}, Pt{106, 69}, Pt{130, 74}, 14)
	appendCurve(&lB, Pt{130, 74}, Pt{134, 73}, Pt{135, 68}, Pt{132, 66}, 6)
	r.lBumper = lB
	r.rBumper = mirrorPoly(lB, BaseWidth*r.scale)

	// 4. Floating curved LT / RT triggers above the shoulders (matching screenshot silhouette).
	lT := make([]Pt, 0, 44)
	lT = append(lT, r.p(111, 14))
	appendCurve(&lT, Pt{111, 14}, Pt{95, 13}, Pt{84, 26}, Pt{80, 48}, 14)
	appendCurve(&lT, Pt{80, 48}, Pt{79, 54}, Pt{82, 56}, Pt{88, 55}, 6)
	appendCurve(&lT, Pt{88, 55}, Pt{98, 53}, Pt{108, 52}, Pt{114, 52}, 8)
	appendCurve(&lT, Pt{114, 52}, Pt{117, 51}, Pt{118, 48}, Pt{118, 42}, 6)
	appendCurve(&lT, Pt{118, 42}, Pt{118, 28}, Pt{117, 15}, Pt{111, 14}, 10)
	r.lTrig = lT
	r.rTrig = mirrorPoly(lT, BaseWidth*r.scale)

	r.lTrigMinY = 13.0 * r.scale
	r.lTrigMaxY = 56.0 * r.scale
}

func mirrorPoly(src []Pt, width float64) []Pt {
	out := make([]Pt, len(src))
	for i := range src {
		p := src[len(src)-1-i]
		out[i] = Pt{X: width - p.X, Y: p.Y}
	}
	return out
}

func (r *Renderer) bakeStaticBase() {
	r.base.Clear()
	pal := PaletteFor(r.theme)
	s := r.scale

	// Subtle drop shadow under controller shell for readability on bright & dark game backgrounds.
	shadowPoly := make([]Pt, len(r.shell))
	for i, pt := range r.shell {
		shadowPoly[i] = Pt{X: pt.X, Y: pt.Y + 3.0*s}
	}
	r.base.FillPolygonAA(shadowPoly, pal.Shadow, -1e9)

	// Main controller shell + crisp rim stroke
	r.base.FillPolygonAA(r.shell, pal.ShellFill, -1e9)
	r.base.StrokePolygon(r.shell, 1.0*s, pal.ShellRim)

	// Top center glossy black panel
	r.base.FillPolygonAA(r.topNotch, pal.TopNotch, -1e9)

	// Stick circular wells (static background)
	r.base.FillCircle(104*s, 122*s, 24.5*s, pal.WellBg)
	r.base.StrokeCircle(104*s, 122*s, 24.5*s, 1.3*s, pal.WellRim)

	r.base.FillCircle(221*s, 160*s, 24.5*s, pal.WellBg)
	r.base.StrokeCircle(221*s, 160*s, 24.5*s, 1.3*s, pal.WellRim)
}

// RenderFrame draws the complete live controller frame and returns the premultiplied BGRA canvas.
func (r *Renderer) RenderFrame(st model.GamepadState, hist *model.InputHistory, now time.Time) *Canvas {
	r.frame.CopyFrom(r.base)
	pal := PaletteFor(r.theme)
	s := r.scale

	// 1. Triggers (LT / RT) with real-time linear fill from bottom to top
	r.drawTrigger(r.lTrig, st.LT, pal)
	r.drawTrigger(r.rTrig, st.RT, pal)

	// 2. Bumpers (LB / RB)
	if st.Pressed(model.BtnLB) {
		r.frame.FillPolygonAA(r.lBumper, pal.BumperActive, -1e9)
	} else {
		r.frame.FillPolygonAA(r.lBumper, pal.BumperBg, -1e9)
	}
	if st.Pressed(model.BtnRB) {
		r.frame.FillPolygonAA(r.rBumper, pal.BumperActive, -1e9)
	} else {
		r.frame.FillPolygonAA(r.rBumper, pal.BumperBg, -1e9)
	}

	// 3. Guide (Xbox) button inside top notch
	if st.Pressed(model.BtnGuide) {
		r.frame.FillRadialGlow(180*s, 81*s, 8*s, 17*s, RGBA{pal.GuideActive.R, pal.GuideActive.G, pal.GuideActive.B, 170})
		r.frame.FillCircle(180*s, 81*s, 10.5*s, pal.GuideActive)
		r.frame.DrawGlyph("X", 180*s, 81*s, 10.5*s, 1.5*s, RGBA{16, 20, 24, 255})
	} else {
		r.frame.StrokeCircle(180*s, 81*s, 9.8*s, 1.2*s, pal.GuideIdle)
		r.frame.DrawGlyph("X", 180*s, 81*s, 9.5*s, 1.25*s, pal.GuideIdle)
	}

	// 4. Analog Sticks (Left & Right)
	r.drawStick(104*s, 122*s, float64(st.LX), float64(-st.LY), st.Pressed(model.BtnLeftThumb), pal)
	r.drawStick(221*s, 160*s, float64(st.RX), float64(-st.RY), st.Pressed(model.BtnRightThumb), pal)

	// 5. Cross D-Pad
	r.drawDPad(139*s, 163*s, st, pal)

	// 6. Center View / Menu buttons + 2x2 player LED dots
	r.drawViewButton(156*s, 121*s, st.Pressed(model.BtnBack), pal)
	r.drawMenuButton(204*s, 121*s, st.Pressed(model.BtnStart), pal)
	r.drawPlayerDots(180*s, 121*s, st.Connected, st.Slot, pal)

	// 7. Face Buttons (A, B, X, Y)
	r.drawFaceButton(257*s, 141.5*s, "A", pal.AccentA, st.Pressed(model.BtnA), pal)
	r.drawFaceButton(277.5*s, 121*s, "B", pal.AccentB, st.Pressed(model.BtnB), pal)
	r.drawFaceButton(236.5*s, 121*s, "X", pal.AccentX, st.Pressed(model.BtnX), pal)
	r.drawFaceButton(257*s, 100.5*s, "Y", pal.AccentY, st.Pressed(model.BtnY), pal)

	// 8. Dim gently if disconnected so user knows overlay is running and waiting for controller
	if !st.Connected {
		r.frame.ScaleAlpha(0.55)
	}

	// 9. Optional Input History strip at the bottom
	if r.showHistory && hist != nil && len(hist.Entries) > 0 {
		r.drawHistoryStrip(hist.Entries, now, pal)
	}

	return r.frame
}

func (r *Renderer) drawTrigger(poly []Pt, val float32, pal Palette) {
	s := r.scale
	r.frame.FillPolygonAA(poly, pal.TriggerBg, -1e9)
	if val > 0.01 {
		fillY := r.lTrigMaxY - float64(val)*(r.lTrigMaxY-r.lTrigMinY)
		fillCol := pal.TriggerFill
		if r.theme == model.ThemeWhite {
			// On white theme, brighten from cyan-tint to crisp vibrant highlight as pressed
			fillCol = RGBA{0, 194, 255, 255}
		}
		r.frame.FillPolygonAA(poly, fillCol, fillY)
	}
	r.frame.StrokePolygon(poly, 0.9*s, pal.TriggerBorder)
}

func (r *Renderer) drawStick(cx, cy, dx, dy float64, clicked bool, pal Palette) {
	s := r.scale
	maxTravel := 10.5 * s
	mag := math.Hypot(dx, dy)
	if mag > 1 {
		dx /= mag
		dy /= mag
		mag = 1
	}
	sx := cx + dx*maxTravel
	sy := cy + dy*maxTravel

	// Subtle directional indicator line/dot when tilted
	if mag > 0.12 {
		r.frame.StrokeCircle(cx, cy, 24.5*s, 1.8*s, RGBA{pal.StickActive.R, pal.StickActive.G, pal.StickActive.B, uint8(170 * mag)})
	}

	// Stick cap
	capCol := pal.StickCap
	innerCol := pal.StickInner
	if clicked {
		r.frame.FillRadialGlow(sx, sy, 14*s, 24*s, RGBA{pal.StickActive.R, pal.StickActive.G, pal.StickActive.B, 175})
		capCol = pal.StickActive
		innerCol = RGBA{
			uint8(min(255, int(pal.StickActive.R)+35)),
			uint8(min(255, int(pal.StickActive.G)+35)),
			uint8(min(255, int(pal.StickActive.B)+35)),
			255,
		}
	}
	r.frame.FillCircle(sx, sy, 16.5*s, capCol)
	r.frame.StrokeCircle(sx, sy, 16.5*s, 1.0*s, RGBA{0, 0, 0, 90})
	r.frame.FillCircle(sx, sy, 12.0*s, innerCol)
	r.frame.StrokeCircle(sx, sy, 12.0*s, 0.8*s, RGBA{0, 0, 0, 55})
}

func (r *Renderer) drawDPad(cx, cy float64, st model.GamepadState, pal Palette) {
	s := r.scale
	armLen := 18.5 * s
	armW := 13.0 * s
	rad := 3.2 * s

	// Base cross
	r.frame.FillRoundedRect(cx-armLen, cy-armW*0.5, armLen*2, armW, rad, pal.DPadBg)
	r.frame.FillRoundedRect(cx-armW*0.5, cy-armLen, armW, armLen*2, rad, pal.DPadBg)

	// Highlight pressed arms cleanly
	hi := pal.DPadActive
	pad := 1.4 * s
	if st.Pressed(model.BtnDPadUp) {
		r.frame.FillRoundedRect(cx-armW*0.5+pad, cy-armLen+pad, armW-2*pad, armLen-pad*0.5, rad*0.7, hi)
	}
	if st.Pressed(model.BtnDPadDown) {
		r.frame.FillRoundedRect(cx-armW*0.5+pad, cy-pad*0.5, armW-2*pad, armLen-pad*0.5, rad*0.7, hi)
	}
	if st.Pressed(model.BtnDPadLeft) {
		r.frame.FillRoundedRect(cx-armLen+pad, cy-armW*0.5+pad, armLen-pad*0.5, armW-2*pad, rad*0.7, hi)
	}
	if st.Pressed(model.BtnDPadRight) {
		r.frame.FillRoundedRect(cx-pad*0.5, cy-armW*0.5+pad, armLen-pad*0.5, armW-2*pad, rad*0.7, hi)
	}

	// Center dimple for authentic Xbox cross feel
	r.frame.FillCircle(cx, cy, 4.2*s, RGBA{0, 0, 0, 65})
}

func (r *Renderer) drawViewButton(cx, cy float64, active bool, pal Palette) {
	s := r.scale
	bg := pal.SmallBtnBg
	ic := pal.SmallBtnIcon
	if active {
		r.frame.FillRadialGlow(cx, cy, 6*s, 13*s, RGBA{pal.SmallBtnAct.R, pal.SmallBtnAct.G, pal.SmallBtnAct.B, 165})
		bg = pal.SmallBtnAct
		ic = RGBA{16, 20, 24, 255}
	}
	r.frame.FillCircle(cx, cy, 7.6*s, bg)
	// Two overlapping tiny rectangles (View icon)
	r.frame.StrokeRoundedRect(cx-3.6*s, cy-3.2*s, 4.5*s, 4.0*s, 0.7*s, 1.0*s, ic)
	r.frame.StrokeRoundedRect(cx-0.9*s, cy-0.8*s, 4.5*s, 4.0*s, 0.7*s, 1.0*s, ic)
}

func (r *Renderer) drawMenuButton(cx, cy float64, active bool, pal Palette) {
	s := r.scale
	bg := pal.SmallBtnBg
	ic := pal.SmallBtnIcon
	if active {
		r.frame.FillRadialGlow(cx, cy, 6*s, 13*s, RGBA{pal.SmallBtnAct.R, pal.SmallBtnAct.G, pal.SmallBtnAct.B, 165})
		bg = pal.SmallBtnAct
		ic = RGBA{16, 20, 24, 255}
	}
	r.frame.FillCircle(cx, cy, 7.6*s, bg)
	// Three horizontal lines (Menu icon)
	for _, dy := range []float64{-2.6, 0, 2.6} {
		r.frame.FillCapsule(cx-3.3*s, cy+dy*s, cx+3.3*s, cy+dy*s, 0.75*s, ic)
	}
}

func (r *Renderer) drawPlayerDots(cx, cy float64, connected bool, slot int, pal Palette) {
	s := r.scale
	offsets := [4]Pt{
		{-3.6, -3.6}, // Player 1 (top-left)
		{3.6, -3.6},  // Player 2 (top-right)
		{-3.6, 3.6},  // Player 3 (bottom-left)
		{3.6, 3.6},   // Player 4 (bottom-right)
	}
	for i, off := range offsets {
		if connected && i == slot {
			r.frame.FillCircle(cx+off.X*s, cy+off.Y*s, 2.5*s, pal.DotActive)
		} else {
			r.frame.FillCircle(cx+off.X*s, cy+off.Y*s, 1.7*s, pal.DotInactive)
		}
	}
}

func (r *Renderer) drawFaceButton(cx, cy float64, label string, accent RGBA, active bool, pal Palette) {
	s := r.scale
	rad := 11.2 * s
	if active {
		r.frame.FillRadialGlow(cx, cy, rad*0.8, rad*1.75, RGBA{accent.R, accent.G, accent.B, 195})
		r.frame.FillCircle(cx, cy, rad, accent)
		r.frame.DrawGlyph(label, cx, cy, 11.2*s, 1.55*s, RGBA{16, 18, 22, 255})
	} else {
		r.frame.FillCircle(cx, cy, rad, pal.FaceBtnBg)
		r.frame.StrokeCircle(cx, cy, rad, 0.9*s, RGBA{255, 255, 255, 45})
		r.frame.DrawGlyph(label, cx, cy, 11.0*s, 1.45*s, accent)
	}
}

func (r *Renderer) drawHistoryStrip(entries []model.HistoryEntry, now time.Time, pal Palette) {
	s := r.scale
	stripY := (BaseHeight + 4) * s
	pillH := 28.0 * s
	pillW := 32.0 * s
	gap := 6.0 * s

	n := len(entries)
	if n > 8 {
		entries = entries[n-8:]
		n = 8
	}
	totalW := float64(n)*pillW + float64(n-1)*gap
	startX := (BaseWidth*s - totalW) * 0.5

	// Backing pill bar
	r.frame.FillRoundedRect(startX-8*s, stripY-4*s, totalW+16*s, pillH+8*s, 10*s, pal.HistoryBg)

	for i, e := range entries {
		age := now.Sub(e.Time).Seconds()
		alpha := 1.0
		if age > 4.0 {
			alpha = clamp01(1.0 - (age-4.0)/2.0)
		}
		if alpha <= 0.12 {
			alpha = 0.25 // keep faint recent sequence visible until replaced
		}
		px := startX + float64(i)*(pillW+gap)
		bg := RGBA{42, 46, 56, uint8(230 * alpha)}
		fg := RGBA{242, 246, 250, uint8(255 * alpha)}
		switch e.Kind {
		case "A":
			bg = RGBA{pal.AccentA.R, pal.AccentA.G, pal.AccentA.B, uint8(235 * alpha)}
			fg = RGBA{14, 18, 22, uint8(255 * alpha)}
		case "B":
			bg = RGBA{pal.AccentB.R, pal.AccentB.G, pal.AccentB.B, uint8(235 * alpha)}
			fg = RGBA{255, 255, 255, uint8(255 * alpha)}
		case "X":
			bg = RGBA{pal.AccentX.R, pal.AccentX.G, pal.AccentX.B, uint8(235 * alpha)}
			fg = RGBA{14, 18, 22, uint8(255 * alpha)}
		case "Y":
			bg = RGBA{pal.AccentY.R, pal.AccentY.G, pal.AccentY.B, uint8(235 * alpha)}
			fg = RGBA{14, 18, 22, uint8(255 * alpha)}
		}
		r.frame.FillRoundedRect(px, stripY, pillW, pillH, 7*s, bg)
		r.frame.DrawLabel(e.Label, px+pillW*0.5, stripY+pillH*0.5, 11.5*s, 1.35*s, fg)
	}
}

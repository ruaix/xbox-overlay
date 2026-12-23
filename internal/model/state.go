package model

import (
	"math"
	"time"
)

// XInput standard button bitmasks (plus Guide at 0x0400 via XInputGetStateEx).
const (
	BtnDPadUp     uint16 = 0x0001
	BtnDPadDown   uint16 = 0x0002
	BtnDPadLeft   uint16 = 0x0004
	BtnDPadRight  uint16 = 0x0008
	BtnStart      uint16 = 0x0010 // Menu
	BtnBack       uint16 = 0x0020 // View
	BtnLeftThumb  uint16 = 0x0040 // L3
	BtnRightThumb uint16 = 0x0080 // R3
	BtnLB         uint16 = 0x0100
	BtnRB         uint16 = 0x0200
	BtnGuide      uint16 = 0x0400 // Xbox button (via XInputGetStateEx)
	BtnA          uint16 = 0x1000
	BtnB          uint16 = 0x2000
	BtnX          uint16 = 0x4000
	BtnY          uint16 = 0x8000
)

// GamepadState holds normalized live controller inputs.
type GamepadState struct {
	Connected bool
	Slot      int // 0..3 (Player 1..4)
	Buttons   uint16
	LT        float32 // 0..1
	RT        float32 // 0..1
	LX        float32 // -1..1 (right positive)
	LY        float32 // -1..1 (up positive)
	RX        float32 // -1..1 (right positive)
	RY        float32 // -1..1 (up positive)
}

// Pressed returns true if the given button bit is active.
func (g GamepadState) Pressed(mask uint16) bool {
	return (g.Buttons & mask) != 0
}

// QuantizedEqual checks whether two states are visually identical to avoid redundant redraws.
func (g GamepadState) QuantizedEqual(o GamepadState) bool {
	if g.Connected != o.Connected || g.Slot != o.Slot || g.Buttons != o.Buttons {
		return false
	}
	const eps = 0.004
	return absf(g.LT-o.LT) < eps &&
		absf(g.RT-o.RT) < eps &&
		absf(g.LX-o.LX) < eps &&
		absf(g.LY-o.LY) < eps &&
		absf(g.RX-o.RX) < eps &&
		absf(g.RY-o.RY) < eps
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// ApplyRadialDeadzone normalizes raw int16 stick axes and applies a radial deadzone (0..0.4).
func ApplyRadialDeadzone(rawX, rawY int16, deadzone float32) (float32, float32) {
	fx := float32(rawX) / 32767.0
	if fx < -1 {
		fx = -1
	}
	fy := float32(rawY) / 32767.0
	if fy < -1 {
		fy = -1
	}
	mag := float32(math.Hypot(float64(fx), float64(fy)))
	if mag <= deadzone {
		return 0, 0
	}
	if mag > 1 {
		mag = 1
	}
	scaled := (mag - deadzone) / (1.0 - deadzone)
	if scaled > 1 {
		scaled = 1
	}
	dirX := fx / mag
	dirY := fy / mag
	return dirX * scaled, dirY * scaled
}

// HistoryEntry represents a recently pressed button for the optional input history strip.
type HistoryEntry struct {
	Label string
	Kind  string // "A", "B", "X", "Y", "D", "T", "S"
	Time  time.Time
}

// InputHistory keeps a rolling window of recent button presses.
type InputHistory struct {
	Entries []HistoryEntry
	MaxLen  int
	prevBtn uint16
	prevLT  bool
	prevRT  bool
}

func NewInputHistory(maxLen int) *InputHistory {
	return &InputHistory{MaxLen: maxLen}
}

// Update detects newly pressed buttons/triggers and appends them. Returns true if changed.
func (h *InputHistory) Update(st GamepadState, now time.Time) bool {
	if !st.Connected {
		h.prevBtn = 0
		h.prevLT = false
		h.prevRT = false
		return false
	}

	changed := false
	newly := st.Buttons &^ h.prevBtn
	h.prevBtn = st.Buttons

	type btnDesc struct {
		mask  uint16
		label string
		kind  string
	}
	order := []btnDesc{
		{BtnA, "A", "A"},
		{BtnB, "B", "B"},
		{BtnX, "X", "X"},
		{BtnY, "Y", "Y"},
		{BtnLB, "LB", "T"},
		{BtnRB, "RB", "T"},
		{BtnDPadUp, "U", "D"},
		{BtnDPadDown, "D", "D"},
		{BtnDPadLeft, "L", "D"},
		{BtnDPadRight, "R", "D"},
		{BtnLeftThumb, "L3", "S"},
		{BtnRightThumb, "R3", "S"},
		{BtnBack, "VW", "S"},
		{BtnStart, "MN", "S"},
	}

	for _, b := range order {
		if (newly & b.mask) != 0 {
			h.push(HistoryEntry{Label: b.label, Kind: b.kind, Time: now})
			changed = true
		}
	}

	ltDown := st.LT > 0.35
	if ltDown && !h.prevLT {
		h.push(HistoryEntry{Label: "LT", Kind: "T", Time: now})
		changed = true
	}
	h.prevLT = ltDown

	rtDown := st.RT > 0.35
	if rtDown && !h.prevRT {
		h.push(HistoryEntry{Label: "RT", Kind: "T", Time: now})
		changed = true
	}
	h.prevRT = rtDown

	return changed
}

func (h *InputHistory) push(e HistoryEntry) {
	h.Entries = append(h.Entries, e)
	if len(h.Entries) > h.MaxLen {
		h.Entries = h.Entries[len(h.Entries)-h.MaxLen:]
	}
}

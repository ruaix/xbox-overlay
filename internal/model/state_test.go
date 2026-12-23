package model

import (
	"math"
	"testing"
	"time"
)

func TestRadialDeadzone(t *testing.T) {
	x, y := ApplyRadialDeadzone(1000, -1000, 0.1)
	if x != 0 || y != 0 {
		t.Fatalf("expected inside deadzone to clamp to 0, got (%v, %v)", x, y)
	}

	x, y = ApplyRadialDeadzone(32767, 0, 0.1)
	if math.Abs(float64(x-1.0)) > 1e-3 || math.Abs(float64(y)) > 1e-3 {
		t.Fatalf("expected full right deflection (1, 0), got (%v, %v)", x, y)
	}
}

func TestInputHistoryRisingEdge(t *testing.T) {
	h := NewInputHistory(4)
	now := time.Now()
	st := GamepadState{Connected: true, Buttons: BtnA, LT: 0.5}
	if !h.Update(st, now) {
		t.Fatalf("expected first press to report change")
	}
	if len(h.Entries) != 2 || h.Entries[0].Label != "A" || h.Entries[1].Label != "LT" {
		t.Fatalf("unexpected history entries: %+v", h.Entries)
	}
	// Holding the same button should not duplicate history entries
	if h.Update(st, now.Add(50*time.Millisecond)) {
		t.Fatalf("expected holding button not to append duplicate entry")
	}
}

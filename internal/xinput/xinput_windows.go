//go:build windows

package xinput

import (
	"syscall"
	"unsafe"

	"xbox-overlay/internal/model"
)

const (
	errorSuccess = 0
)

type rawGamepad struct {
	Buttons      uint16
	LeftTrigger  uint8
	RightTrigger uint8
	ThumbLX      int16
	ThumbLY      int16
	ThumbRX      int16
	ThumbRY      int16
}

type rawState struct {
	PacketNumber uint32
	Gamepad      rawGamepad
}

// Reader polls connected Xbox (XInput) controllers directly via Windows XInput DLLs.
// It uses read-only public OS APIs with zero hooks or game process injection.
type Reader struct {
	getStateAddr uintptr
	lastSlot     int
}

func NewReader() *Reader {
	r := &Reader{lastSlot: 0}
	dllNames := []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"}
	for _, name := range dllNames {
		h, err := syscall.LoadLibrary(name)
		if err != nil {
			continue
		}
		// Try undocumented ordinal 100 (XInputGetStateEx) first to also detect the Xbox Guide button.
		if addr := getProcByOrdinal(h, 100); addr != 0 {
			r.getStateAddr = addr
			return r
		}
		if addr, err := syscall.GetProcAddress(h, "XInputGetState"); err == nil && addr != 0 {
			r.getStateAddr = addr
			return r
		}
	}
	return r
}

var (
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	procGetProcAddr = kernel32.NewProc("GetProcAddress")
)

func getProcByOrdinal(module syscall.Handle, ordinal uintptr) uintptr {
	ret, _, _ := procGetProcAddr.Call(uintptr(module), ordinal)
	return ret
}

func (r *Reader) readSlot(slot int) (rawState, bool) {
	var st rawState
	if r.getStateAddr == 0 || slot < 0 || slot > 3 {
		return st, false
	}
	ret, _, _ := syscall.SyscallN(r.getStateAddr, uintptr(slot), uintptr(unsafe.Pointer(&st)))
	return st, ret == errorSuccess
}

// Poll returns the live normalized state of the selected (or auto-detected) Xbox controller.
func (r *Reader) Poll(preferredSlot int, deadzone float32) model.GamepadState {
	if preferredSlot >= 0 && preferredSlot <= 3 {
		if raw, ok := r.readSlot(preferredSlot); ok {
			r.lastSlot = preferredSlot
			return convert(raw, preferredSlot, deadzone)
		}
		return model.GamepadState{Connected: false, Slot: preferredSlot}
	}

	// Auto mode: check last active slot first, then scan 0..3.
	if raw, ok := r.readSlot(r.lastSlot); ok {
		return convert(raw, r.lastSlot, deadzone)
	}
	for slot := 0; slot < 4; slot++ {
		if slot == r.lastSlot {
			continue
		}
		if raw, ok := r.readSlot(slot); ok {
			r.lastSlot = slot
			return convert(raw, slot, deadzone)
		}
	}
	return model.GamepadState{Connected: false, Slot: 0}
}

func convert(raw rawState, slot int, deadzone float32) model.GamepadState {
	lx, ly := model.ApplyRadialDeadzone(raw.Gamepad.ThumbLX, raw.Gamepad.ThumbLY, deadzone)
	rx, ry := model.ApplyRadialDeadzone(raw.Gamepad.ThumbRX, raw.Gamepad.ThumbRY, deadzone)
	return model.GamepadState{
		Connected: true,
		Slot:      slot,
		Buttons:   raw.Gamepad.Buttons,
		LT:        float32(raw.Gamepad.LeftTrigger) / 255.0,
		RT:        float32(raw.Gamepad.RightTrigger) / 255.0,
		LX:        lx,
		LY:        ly,
		RX:        rx,
		RY:        ry,
	}
}

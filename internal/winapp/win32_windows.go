//go:build windows

package winapp

import (
	"syscall"
	"unsafe"
)

var (
	modUser32   = syscall.NewLazyDLL("user32.dll")
	modGdi32    = syscall.NewLazyDLL("gdi32.dll")
	modKernel32 = syscall.NewLazyDLL("kernel32.dll")
	modShell32  = syscall.NewLazyDLL("shell32.dll")

	procRegisterClassExW          = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW           = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow             = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW            = modUser32.NewProc("DefWindowProcW")
	procGetMessageW               = modUser32.NewProc("GetMessageW")
	procTranslateMessage          = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW          = modUser32.NewProc("DispatchMessageW")
	procPostQuitMessage           = modUser32.NewProc("PostQuitMessage")
	procPostMessageW              = modUser32.NewProc("PostMessageW")
	procShowWindow                = modUser32.NewProc("ShowWindow")
	procSetWindowPos              = modUser32.NewProc("SetWindowPos")
	procGetWindowLongPtrW         = modUser32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW         = modUser32.NewProc("SetWindowLongPtrW")
	procUpdateLayeredWindow       = modUser32.NewProc("UpdateLayeredWindow")
	procGetDC                     = modUser32.NewProc("GetDC")
	procReleaseDC                 = modUser32.NewProc("ReleaseDC")
	procSetTimer                  = modUser32.NewProc("SetTimer")
	procKillTimer                 = modUser32.NewProc("KillTimer")
	procRegisterHotKey            = modUser32.NewProc("RegisterHotKey")
	procUnregisterHotKey          = modUser32.NewProc("UnregisterHotKey")
	procLoadCursorW               = modUser32.NewProc("LoadCursorW")
	procSetCapture                = modUser32.NewProc("SetCapture")
	procReleaseCapture            = modUser32.NewProc("ReleaseCapture")
	procGetCursorPos              = modUser32.NewProc("GetCursorPos")
	procCreatePopupMenu           = modUser32.NewProc("CreatePopupMenu")
	procAppendMenuW               = modUser32.NewProc("AppendMenuW")
	procTrackPopupMenu            = modUser32.NewProc("TrackPopupMenu")
	procDestroyMenu               = modUser32.NewProc("DestroyMenu")
	procSetForegroundWindow       = modUser32.NewProc("SetForegroundWindow")
	procSystemParametersInfoW     = modUser32.NewProc("SystemParametersInfoW")
	procGetSystemMetrics          = modUser32.NewProc("GetSystemMetrics")
	procCreateIconIndirect        = modUser32.NewProc("CreateIconIndirect")
	procDestroyIcon               = modUser32.NewProc("DestroyIcon")
	procSetProcessDpiAwareCtx     = modUser32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware        = modUser32.NewProc("SetProcessDPIAware")
	procRegisterWindowMessageW    = modUser32.NewProc("RegisterWindowMessageW")

	procCreateCompatibleDC = modGdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = modGdi32.NewProc("DeleteDC")
	procCreateDIBSection   = modGdi32.NewProc("CreateDIBSection")
	procCreateBitmap       = modGdi32.NewProc("CreateBitmap")
	procSelectObject       = modGdi32.NewProc("SelectObject")
	procDeleteObject       = modGdi32.NewProc("DeleteObject")

	procGetModuleHandleW = modKernel32.NewProc("GetModuleHandleW")
	procCreateMutexW     = modKernel32.NewProc("CreateMutexW")

	procShellNotifyIconW = modShell32.NewProc("Shell_NotifyIconW")
)

const (
	wsPopup = 0x80000000

	wsExTopmost     = 0x00000008
	wsExTransparent = 0x00000020
	wsExToolWindow  = 0x00000080
	wsExLayered     = 0x00080000
	wsExNoActivate  = 0x08000000

	swHide       = 0
	swShowNoAct  = 4
	swShowNA     = 8

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020

	hwndTopmost = ^uintptr(0) // (HWND)-1

	wmNull          = 0x0000
	wmDestroy       = 0x0002
	wmCommand       = 0x0111
	wmTimer         = 0x0113
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmHotKey        = 0x0312
	wmApp           = 0x8000
	wmTrayIcon      = wmApp + 1

	ulwAlpha   = 0x00000002
	acSrcOver  = 0x00
	acSrcAlpha = 0x01
	biRGB      = 0
	dibRGBCols = 0

	modControl  = 0x0002
	modShift    = 0x0004
	modNoRepeat = 0x4000
	vkH         = 0x48
	vkL         = 0x4C

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString    = 0x00000000
	mfChecked   = 0x00000008
	mfPopup     = 0x00000010
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020
	tpmReturnCmd   = 0x0100

	spiGetWorkArea  = 0x0030
	smXVirtualScr   = 76
	smYVirtualScr   = 77
	smCXVirtualScr  = 78
	smCYVirtualScr  = 79
	idcSizeAll      = 32646
	errorAlreadyEx  = 183
)

type point struct {
	X, Y int32
}

type size struct {
	CX, CY int32
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type notifyIconDataW struct {
	CbSize            uint32
	Hwnd              uintptr
	UID               uint32
	UFlags            uint32
	UCallbackMessage  uint32
	HIcon             uintptr
	SzTip             [128]uint16
	DwState           uint32
	DwStateMask       uint32
	SzInfo            [256]uint16
	UTimeoutOrVersion uint32
	SzInfoTitle       [64]uint16
	DwInfoFlags       uint32
	GuidItem          guid
	HBalloonIcon      uintptr
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func copyUTF16(dst []uint16, s string) {
	src, _ := syscall.UTF16FromString(s)
	n := len(src)
	if n > len(dst) {
		n = len(dst)
	}
	copy(dst[:n], src[:n])
	if len(dst) > 0 {
		dst[len(dst)-1] = 0
	}
}

func enableDPIAwareness() {
	if procSetProcessDpiAwareCtx.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (HANDLE)-4
		ctx := ^uintptr(3)
		ret, _, _ := procSetProcessDpiAwareCtx.Call(ctx)
		if ret != 0 {
			return
		}
	}
	if procSetProcessDPIAware.Find() == nil {
		procSetProcessDPIAware.Call()
	}
}

func checkSingleInstance(name string) bool {
	h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16Ptr(name))))
	if h == 0 {
		return true
	}
	if errno, ok := err.(syscall.Errno); ok && errno == errorAlreadyEx {
		return false
	}
	return true
}

func getWorkArea() rect {
	var r rect
	procSystemParametersInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0)
	if r.Right <= r.Left || r.Bottom <= r.Top {
		r = rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	}
	return r
}

func getVirtualScreen() rect {
	vx, _, _ := procGetSystemMetrics.Call(smXVirtualScr)
	vy, _, _ := procGetSystemMetrics.Call(smYVirtualScr)
	vw, _, _ := procGetSystemMetrics.Call(smCXVirtualScr)
	vh, _, _ := procGetSystemMetrics.Call(smCYVirtualScr)
	x := int32(vx)
	y := int32(vy)
	w := int32(vw)
	h := int32(vh)
	if w <= 0 || h <= 0 {
		return getWorkArea()
	}
	return rect{Left: x, Top: y, Right: x + w, Bottom: y + h}
}

func gwlExStyleIndex() uintptr {
	idx := -20
	return uintptr(idx)
}

func createDIBFromBGRA(w, h int) (memDC uintptr, hBmp uintptr, prevObj uintptr, bits []byte) {
	screenDC, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, _ = procCreateCompatibleDC.Call(screenDC)
	var bi bitmapInfo
	bi.BmiHeader = bitmapInfoHeader{
		BiSize:        uint32(unsafe.Sizeof(bi.BmiHeader)),
		BiWidth:       int32(w),
		BiHeight:      -int32(h), // top-down DIB
		BiPlanes:      1,
		BiBitCount:    32,
		BiCompression: biRGB,
	}
	var ptr unsafe.Pointer
	hBmp, _, _ = procCreateDIBSection.Call(
		memDC,
		uintptr(unsafe.Pointer(&bi)),
		dibRGBCols,
		uintptr(unsafe.Pointer(&ptr)),
		0,
		0,
	)
	if hBmp == 0 || ptr == nil {
		if memDC != 0 {
			procDeleteDC.Call(memDC)
		}
		return 0, 0, 0, nil
	}
	prevObj, _, _ = procSelectObject.Call(memDC, hBmp)
	bits = unsafe.Slice((*byte)(ptr), w*h*4)
	return memDC, hBmp, prevObj, bits
}

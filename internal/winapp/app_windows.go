//go:build windows

package winapp

import (
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"xbox-overlay/internal/model"
	"xbox-overlay/internal/render"
	"xbox-overlay/internal/xinput"
)

const (
	timerPollID  = 1
	hotkeyHideID = 101
	hotkeyLockID = 102
	trayIconID   = 1

	cmdToggleLock   = 1001
	cmdToggleHide   = 1002
	cmdToggleHist   = 1003
	cmdResetPos     = 1004
	cmdExit         = 1099

	cmdThemeWhite = 1101
	cmdThemeDark  = 1102
	cmdThemeGlass = 1103

	cmdScale60  = 1201
	cmdScale80  = 1202
	cmdScale100 = 1203
	cmdScale125 = 1204
	cmdScale150 = 1205

	cmdAlpha100 = 1301
	cmdAlpha85  = 1302
	cmdAlpha70  = 1303
	cmdAlpha50  = 1304

	cmdDZ0  = 1401
	cmdDZ5  = 1402
	cmdDZ8  = 1403
	cmdDZ15 = 1404

	cmdSlotAuto = 1500
	cmdSlot1    = 1501
	cmdSlot2    = 1502
	cmdSlot3    = 1503
	cmdSlot4    = 1504
)

type App struct {
	hwnd             uintptr
	trayIcon         uintptr
	taskbarCreatedMs uint32

	cfg      model.Config
	hidden   bool
	reader   *xinput.Reader
	renderer *render.Renderer
	history  *model.InputHistory

	memDC   uintptr
	hBmp    uintptr
	prevObj uintptr
	dibBits []byte
	dibW    int
	dibH    int

	lastState   model.GamepadState
	hasRendered bool
	lastHistRed time.Time

	dragging  bool
	dragStart point
	winStartX int
	winStartY int
}

var activeApp *App

// Run starts the native Windows overlay application on the current OS thread.
func Run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	enableDPIAwareness()
	if !checkSingleInstance("Local\\XboxOverlay_SingleInstance_v1") {
		return
	}

	app := &App{
		cfg:     model.LoadConfig(),
		reader:  xinput.NewReader(),
		history: model.NewInputHistory(8),
	}
	activeApp = app

	app.renderer = render.NewRenderer(app.cfg.Theme, app.cfg.Scale, app.cfg.ShowHistory)
	w, h := app.renderer.Size()

	if !app.cfg.HasPosition {
		app.resetPositionToBottomRight(w, h)
	} else {
		app.clampPosition(w, h)
	}

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className := utf16Ptr("XboxOverlayLayeredWindowClass")
	cursor, _, _ := procLoadCursorW.Call(0, idcSizeAll)
	app.trayIcon = createTrayIcon()

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     hInst,
		HIcon:         app.trayIcon,
		HIconSm:       app.trayIcon,
		HCursor:       cursor,
		LpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	exStyle := uintptr(wsExLayered | wsExTopmost | wsExToolWindow | wsExNoActivate)
	if app.cfg.ClickThrough {
		exStyle |= wsExTransparent
	}

	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("XboxOverlay"))),
		wsPopup,
		uintptr(app.cfg.X),
		uintptr(app.cfg.Y),
		uintptr(w),
		uintptr(h),
		0,
		0,
		hInst,
		0,
	)
	if hwnd == 0 {
		return
	}
	app.hwnd = hwnd
	app.taskbarCreatedMs = uint32(func() uintptr {
		r, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(utf16Ptr("TaskbarCreated"))))
		return r
	}())

	app.allocDIB(w, h)
	app.addTrayIcon()

	// Global hotkeys: Ctrl+Shift+H (Hide/Show), Ctrl+Shift+L (Lock click-through)
	procRegisterHotKey.Call(hwnd, hotkeyHideID, modControl|modShift|modNoRepeat, vkH)
	procRegisterHotKey.Call(hwnd, hotkeyLockID, modControl|modShift|modNoRepeat, vkL)

	// Render first frame before showing window
	app.pollAndRender(true)
	procShowWindow.Call(hwnd, swShowNA)
	procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)

	// 16 ms polling timer (~60 FPS)
	procSetTimer.Call(hwnd, timerPollID, 16, 0)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	app.cleanup()
}

func (a *App) cleanup() {
	procKillTimer.Call(a.hwnd, timerPollID)
	procUnregisterHotKey.Call(a.hwnd, hotkeyHideID)
	procUnregisterHotKey.Call(a.hwnd, hotkeyLockID)
	a.removeTrayIcon()
	a.freeDIB()
	if a.trayIcon != 0 {
		procDestroyIcon.Call(a.trayIcon)
		a.trayIcon = 0
	}
}

func (a *App) allocDIB(w, h int) {
	a.freeDIB()
	a.memDC, a.hBmp, a.prevObj, a.dibBits = createDIBFromBGRA(w, h)
	a.dibW = w
	a.dibH = h
}

func (a *App) freeDIB() {
	if a.memDC != 0 {
		if a.prevObj != 0 {
			procSelectObject.Call(a.memDC, a.prevObj)
			a.prevObj = 0
		}
		if a.hBmp != 0 {
			procDeleteObject.Call(a.hBmp)
			a.hBmp = 0
		}
		procDeleteDC.Call(a.memDC)
		a.memDC = 0
	}
	a.dibBits = nil
}

func (a *App) resetPositionToBottomRight(w, h int) {
	wa := getWorkArea()
	margin := 28
	a.cfg.X = int(wa.Right) - w - margin
	a.cfg.Y = int(wa.Bottom) - h - margin
	a.cfg.HasPosition = true
	a.clampPosition(w, h)
}

func (a *App) clampPosition(w, h int) {
	vs := getVirtualScreen()
	minX := int(vs.Left) - w/2
	maxX := int(vs.Right) - w/2
	minY := int(vs.Top)
	maxY := int(vs.Bottom) - h/2
	if a.cfg.X < minX {
		a.cfg.X = minX
	}
	if a.cfg.X > maxX {
		a.cfg.X = maxX
	}
	if a.cfg.Y < minY {
		a.cfg.Y = minY
	}
	if a.cfg.Y > maxY {
		a.cfg.Y = maxY
	}
}

func (a *App) applyClickThrough() {
	exStyle, _, _ := procGetWindowLongPtrW.Call(a.hwnd, gwlExStyleIndex())
	if a.cfg.ClickThrough {
		exStyle |= wsExTransparent
	} else {
		exStyle &^= wsExTransparent
	}
	procSetWindowLongPtrW.Call(a.hwnd, gwlExStyleIndex(), exStyle)
	procSetWindowPos.Call(a.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpFrameChanged)
	a.updateTrayTooltip()
}

func (a *App) applyVisibility() {
	if a.hidden {
		procShowWindow.Call(a.hwnd, swHide)
	} else {
		a.pollAndRender(true)
		procShowWindow.Call(a.hwnd, swShowNA)
		procSetWindowPos.Call(a.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	}
	a.updateTrayTooltip()
}

func (a *App) reconfigureRenderer() {
	oldW, oldH := a.renderer.Size()
	a.renderer.Configure(a.cfg.Theme, a.cfg.Scale, a.cfg.ShowHistory)
	newW, newH := a.renderer.Size()
	// Keep bottom-right anchor steady when resizing or toggling history strip
	a.cfg.X += (oldW - newW)
	a.cfg.Y += (oldH - newH)
	a.clampPosition(newW, newH)
	if newW != a.dibW || newH != a.dibH {
		a.allocDIB(newW, newH)
	}
	model.SaveConfig(a.cfg)
	a.pollAndRender(true)
}

func (a *App) pollAndRender(force bool) {
	if a.hidden && !force {
		return
	}
	now := time.Now()
	st := a.reader.Poll(a.cfg.Slot, a.cfg.Deadzone)
	histChanged := false
	if a.cfg.ShowHistory {
		histChanged = a.history.Update(st, now)
	}

	// Periodically refresh history fade while recent items are fading (4s..6s)
	histFading := false
	if a.cfg.ShowHistory && len(a.history.Entries) > 0 && now.Sub(a.lastHistRed) >= 120*time.Millisecond {
		latestAge := now.Sub(a.history.Entries[len(a.history.Entries)-1].Time).Seconds()
		if latestAge > 3.8 && latestAge < 6.5 {
			histFading = true
			a.lastHistRed = now
		}
	}

	if !force && a.hasRendered && !histChanged && !histFading && st.QuantizedEqual(a.lastState) {
		return
	}

	a.lastState = st
	a.hasRendered = true
	canvas := a.renderer.RenderFrame(st, a.history, now)
	a.presentCanvas(canvas)
}

func (a *App) presentCanvas(c *render.Canvas) {
	if a.memDC == 0 || len(a.dibBits) != len(c.Pix) {
		return
	}
	copy(a.dibBits, c.Pix)

	screenDC, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screenDC)

	dstPt := point{X: int32(a.cfg.X), Y: int32(a.cfg.Y)}
	sz := size{CX: int32(c.W), CY: int32(c.H)}
	srcPt := point{X: 0, Y: 0}
	blend := blendFunction{
		BlendOp:             acSrcOver,
		BlendFlags:          0,
		SourceConstantAlpha: a.cfg.Opacity,
		AlphaFormat:         acSrcAlpha,
	}

	procUpdateLayeredWindow.Call(
		a.hwnd,
		screenDC,
		uintptr(unsafe.Pointer(&dstPt)),
		uintptr(unsafe.Pointer(&sz)),
		a.memDC,
		uintptr(unsafe.Pointer(&srcPt)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)
}

func (a *App) trayTooltipText() string {
	lockTxt := "可拖动"
	if a.cfg.ClickThrough {
		lockTxt = "已锁定穿透"
	}
	if a.hidden {
		return fmt.Sprintf("Xbox 手柄悬浮窗（已隐藏 | %s）", lockTxt)
	}
	return fmt.Sprintf("Xbox 手柄悬浮窗（%s | 右键设置）", lockTxt)
}

func (a *App) addTrayIcon() {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = a.hwnd
	nid.UID = trayIconID
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmTrayIcon
	nid.HIcon = a.trayIcon
	copyUTF16(nid.SzTip[:], a.trayTooltipText())
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func (a *App) updateTrayTooltip() {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = a.hwnd
	nid.UID = trayIconID
	nid.UFlags = nifTip
	copyUTF16(nid.SzTip[:], a.trayTooltipText())
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (a *App) removeTrayIcon() {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = a.hwnd
	nid.UID = trayIconID
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func (a *App) showContextMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	addItem := func(m uintptr, id uintptr, label string, checked bool) {
		flags := uintptr(mfString)
		if checked {
			flags |= mfChecked
		}
		procAppendMenuW.Call(m, flags, id, uintptr(unsafe.Pointer(utf16Ptr(label))))
	}
	addSep := func(m uintptr) {
		procAppendMenuW.Call(m, mfSeparator, 0, 0)
	}

	addItem(menu, cmdToggleLock, "锁定位置（鼠标穿透）   Ctrl+Shift+L", a.cfg.ClickThrough)
	hideLabel := "隐藏手柄   Ctrl+Shift+H"
	if a.hidden {
		hideLabel = "显示手柄   Ctrl+Shift+H"
	}
	addItem(menu, cmdToggleHide, hideLabel, a.hidden)
	addItem(menu, cmdToggleHist, "显示按键历史（连招条）", a.cfg.ShowHistory)
	addSep(menu)

	// Theme submenu
	themeMenu, _, _ := procCreatePopupMenu.Call()
	addItem(themeMenu, cmdThemeWhite, "白色经典（截图同款）", a.cfg.Theme == model.ThemeWhite)
	addItem(themeMenu, cmdThemeDark, "黑色磨砂", a.cfg.Theme == model.ThemeDark)
	addItem(themeMenu, cmdThemeGlass, "极简半透明", a.cfg.Theme == model.ThemeGlass)
	procAppendMenuW.Call(menu, mfPopup, themeMenu, uintptr(unsafe.Pointer(utf16Ptr("外观主题"))))

	// Scale submenu
	scaleMenu, _, _ := procCreatePopupMenu.Call()
	addItem(scaleMenu, cmdScale60, "60%（迷你）", approxEq(a.cfg.Scale, 0.6))
	addItem(scaleMenu, cmdScale80, "80%（小）", approxEq(a.cfg.Scale, 0.8))
	addItem(scaleMenu, cmdScale100, "100%（默认）", approxEq(a.cfg.Scale, 1.0))
	addItem(scaleMenu, cmdScale125, "125%（大）", approxEq(a.cfg.Scale, 1.25))
	addItem(scaleMenu, cmdScale150, "150%（超大）", approxEq(a.cfg.Scale, 1.5))
	procAppendMenuW.Call(menu, mfPopup, scaleMenu, uintptr(unsafe.Pointer(utf16Ptr("大小缩放"))))

	// Opacity submenu
	alphaMenu, _, _ := procCreatePopupMenu.Call()
	addItem(alphaMenu, cmdAlpha100, "100%（不透明）", a.cfg.Opacity >= 245)
	addItem(alphaMenu, cmdAlpha85, "85%", a.cfg.Opacity >= 200 && a.cfg.Opacity < 245)
	addItem(alphaMenu, cmdAlpha70, "70%", a.cfg.Opacity >= 160 && a.cfg.Opacity < 200)
	addItem(alphaMenu, cmdAlpha50, "50%", a.cfg.Opacity < 160)
	procAppendMenuW.Call(menu, mfPopup, alphaMenu, uintptr(unsafe.Pointer(utf16Ptr("整体透明度"))))

	// Deadzone submenu
	dzMenu, _, _ := procCreatePopupMenu.Call()
	addItem(dzMenu, cmdDZ0, "关闭（0%）", a.cfg.Deadzone < 0.02)
	addItem(dzMenu, cmdDZ5, "轻度（5%）", a.cfg.Deadzone >= 0.02 && a.cfg.Deadzone < 0.065)
	addItem(dzMenu, cmdDZ8, "默认（8%）", a.cfg.Deadzone >= 0.065 && a.cfg.Deadzone < 0.12)
	addItem(dzMenu, cmdDZ15, "防漂移（15%）", a.cfg.Deadzone >= 0.12)
	procAppendMenuW.Call(menu, mfPopup, dzMenu, uintptr(unsafe.Pointer(utf16Ptr("摇杆死区"))))

	// Slot submenu
	slotMenu, _, _ := procCreatePopupMenu.Call()
	addItem(slotMenu, cmdSlotAuto, "自动识别", a.cfg.Slot == -1)
	addItem(slotMenu, cmdSlot1, "玩家 1（P1）", a.cfg.Slot == 0)
	addItem(slotMenu, cmdSlot2, "玩家 2（P2）", a.cfg.Slot == 1)
	addItem(slotMenu, cmdSlot3, "玩家 3（P3）", a.cfg.Slot == 2)
	addItem(slotMenu, cmdSlot4, "玩家 4（P4）", a.cfg.Slot == 3)
	procAppendMenuW.Call(menu, mfPopup, slotMenu, uintptr(unsafe.Pointer(utf16Ptr("手柄槽位"))))

	addSep(menu)
	addItem(menu, cmdResetPos, "重置位置到右下角", false)
	addItem(menu, cmdExit, "退出", false)

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmBottomAlign|tpmReturnCmd,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		a.hwnd,
		0,
	)
	procPostMessageW.Call(a.hwnd, wmNull, 0, 0)
	if cmd != 0 {
		a.handleCommand(int(cmd))
	}
}

func (a *App) handleCommand(cmd int) {
	switch cmd {
	case cmdToggleLock:
		a.cfg.ClickThrough = !a.cfg.ClickThrough
		a.applyClickThrough()
		model.SaveConfig(a.cfg)
	case cmdToggleHide:
		a.hidden = !a.hidden
		a.applyVisibility()
	case cmdToggleHist:
		a.cfg.ShowHistory = !a.cfg.ShowHistory
		a.reconfigureRenderer()
	case cmdThemeWhite:
		a.cfg.Theme = model.ThemeWhite
		a.reconfigureRenderer()
	case cmdThemeDark:
		a.cfg.Theme = model.ThemeDark
		a.reconfigureRenderer()
	case cmdThemeGlass:
		a.cfg.Theme = model.ThemeGlass
		a.reconfigureRenderer()
	case cmdScale60:
		a.cfg.Scale = 0.6
		a.reconfigureRenderer()
	case cmdScale80:
		a.cfg.Scale = 0.8
		a.reconfigureRenderer()
	case cmdScale100:
		a.cfg.Scale = 1.0
		a.reconfigureRenderer()
	case cmdScale125:
		a.cfg.Scale = 1.25
		a.reconfigureRenderer()
	case cmdScale150:
		a.cfg.Scale = 1.5
		a.reconfigureRenderer()
	case cmdAlpha100:
		a.cfg.Opacity = 255
		model.SaveConfig(a.cfg)
		a.pollAndRender(true)
	case cmdAlpha85:
		a.cfg.Opacity = 217
		model.SaveConfig(a.cfg)
		a.pollAndRender(true)
	case cmdAlpha70:
		a.cfg.Opacity = 179
		model.SaveConfig(a.cfg)
		a.pollAndRender(true)
	case cmdAlpha50:
		a.cfg.Opacity = 128
		model.SaveConfig(a.cfg)
		a.pollAndRender(true)
	case cmdDZ0:
		a.cfg.Deadzone = 0.0
		model.SaveConfig(a.cfg)
	case cmdDZ5:
		a.cfg.Deadzone = 0.05
		model.SaveConfig(a.cfg)
	case cmdDZ8:
		a.cfg.Deadzone = 0.08
		model.SaveConfig(a.cfg)
	case cmdDZ15:
		a.cfg.Deadzone = 0.15
		model.SaveConfig(a.cfg)
	case cmdSlotAuto:
		a.cfg.Slot = -1
		model.SaveConfig(a.cfg)
		a.pollAndRender(true)
	case cmdSlot1, cmdSlot2, cmdSlot3, cmdSlot4:
		a.cfg.Slot = cmd - cmdSlot1
		model.SaveConfig(a.cfg)
		a.pollAndRender(true)
	case cmdResetPos:
		w, h := a.renderer.Size()
		a.resetPositionToBottomRight(w, h)
		model.SaveConfig(a.cfg)
		a.pollAndRender(true)
	case cmdExit:
		procDestroyWindow.Call(a.hwnd)
	}
}

func approxEq(a, b float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 0.05
}

func wndProc(hwnd uintptr, umsg uint32, wParam, lParam uintptr) uintptr {
	a := activeApp
	if a != nil && a.taskbarCreatedMs != 0 && umsg == a.taskbarCreatedMs {
		a.addTrayIcon()
		return 0
	}

	switch umsg {
	case wmTimer:
		if a != nil && wParam == timerPollID {
			a.pollAndRender(false)
		}
		return 0

	case wmHotKey:
		if a != nil {
			switch wParam {
			case hotkeyHideID:
				a.handleCommand(cmdToggleHide)
			case hotkeyLockID:
				a.handleCommand(cmdToggleLock)
			}
		}
		return 0

	case wmLButtonDown:
		if a != nil && !a.cfg.ClickThrough {
			var pt point
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			a.dragging = true
			a.dragStart = pt
			a.winStartX = a.cfg.X
			a.winStartY = a.cfg.Y
			procSetCapture.Call(hwnd)
		}
		return 0

	case wmMouseMove:
		if a != nil && a.dragging {
			var pt point
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			a.cfg.X = a.winStartX + int(pt.X-a.dragStart.X)
			a.cfg.Y = a.winStartY + int(pt.Y-a.dragStart.Y)
			procSetWindowPos.Call(
				hwnd,
				hwndTopmost,
				uintptr(a.cfg.X),
				uintptr(a.cfg.Y),
				0,
				0,
				swpNoSize|swpNoActivate,
			)
		}
		return 0

	case wmLButtonUp:
		if a != nil && a.dragging {
			a.dragging = false
			procReleaseCapture.Call()
			w, h := a.renderer.Size()
			a.clampPosition(w, h)
			a.cfg.HasPosition = true
			model.SaveConfig(a.cfg)
			procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(a.cfg.X), uintptr(a.cfg.Y), 0, 0, swpNoSize|swpNoActivate)
		}
		return 0

	case wmRButtonUp:
		if a != nil {
			a.showContextMenu()
		}
		return 0

	case wmTrayIcon:
		if a != nil {
			event := uint32(lParam & 0xFFFF)
			switch event {
			case wmRButtonUp:
				a.showContextMenu()
			case wmLButtonDblClk:
				a.handleCommand(cmdToggleHide)
			}
		}
		return 0

	case wmCommand:
		if a != nil {
			a.handleCommand(int(wParam & 0xFFFF))
		}
		return 0

	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(umsg), wParam, lParam)
	return ret
}

// createTrayIcon renders a crisp 32x32 green/white Xbox-inspired badge as a Win32 HICON.
func createTrayIcon() uintptr {
	const sz = 32
	c := render.NewCanvas(sz, sz)
	c.FillRoundedRect(1, 1, 30, 30, 8, render.RGBA{R: 16, G: 124, B: 16, A: 255})
	c.StrokeRoundedRect(1.5, 1.5, 29, 29, 8, 1.2, render.RGBA{R: 255, G: 255, B: 255, A: 160})
	// Miniature white gamepad silhouette inside icon
	c.FillRoundedRect(6, 10, 20, 11, 5, render.RGBA{R: 248, G: 250, B: 252, A: 255})
	c.FillCircle(9.5, 19.5, 4.2, render.RGBA{R: 248, G: 250, B: 252, A: 255})
	c.FillCircle(22.5, 19.5, 4.2, render.RGBA{R: 248, G: 250, B: 252, A: 255})
	// Tiny stick & ABXY dots
	c.FillCircle(11.5, 14.5, 2.2, render.RGBA{R: 20, G: 24, B: 28, A: 255})
	c.FillCircle(20.5, 12.8, 1.3, render.RGBA{R: 245, G: 200, B: 36, A: 255})
	c.FillCircle(20.5, 16.4, 1.3, render.RGBA{R: 30, G: 185, B: 90, A: 255})
	c.FillCircle(18.7, 14.6, 1.3, render.RGBA{R: 46, G: 156, B: 245, A: 255})
	c.FillCircle(22.3, 14.6, 1.3, render.RGBA{R: 235, G: 68, B: 68, A: 255})

	memDC, hBmpColor, prevObj, bits := createDIBFromBGRA(sz, sz)
	if hBmpColor == 0 {
		return 0
	}
	copy(bits, c.Pix)
	procSelectObject.Call(memDC, prevObj)
	procDeleteDC.Call(memDC)

	var maskBits [sz * sz / 8]byte
	hBmpMask, _, _ := procCreateBitmap.Call(sz, sz, 1, 1, uintptr(unsafe.Pointer(&maskBits[0])))
	ii := iconInfo{
		FIcon:    1,
		HbmMask:  hBmpMask,
		HbmColor: hBmpColor,
	}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	procDeleteObject.Call(hBmpColor)
	if hBmpMask != 0 {
		procDeleteObject.Call(hBmpMask)
	}
	return hIcon
}

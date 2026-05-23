package main

import (
	_ "embed"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/getlantern/systray"
)

//go:embed icones/app_icon.ico
var appIcon []byte

//go:embed icones/main_icon.ico
var mainIcon []byte

var version = "dev"

type PowerPlan struct {
	GUID string
	Name string
}

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetIcon(appIcon)
	systray.SetTitle("PlanPatrol")

	plans := getPowerPlans()
	activeGUID := getActivePlan()

	activeName := ""
	for _, p := range plans {
		if p.GUID == activeGUID {
			activeName = p.Name
			break
		}
	}
	if activeName == "" {
		activeName = "Unknown"
	}
	systray.SetTooltip("PlanPatrol - " + activeName)

	var items []*systray.MenuItem
	planSelected := make(chan int)

	for i, plan := range plans {
		item := systray.AddMenuItemCheckbox(plan.Name, fmt.Sprintf("Switch to %s power plan", plan.Name), plan.GUID == activeGUID)
		items = append(items, item)

		idx := i
		go func() {
			for range items[idx].ClickedCh {
				planSelected <- idx
			}
		}()
	}

	if len(plans) == 0 {
		noPlan := systray.AddMenuItem("No power plans found", "")
		noPlan.Disable()
	}

	systray.AddSeparator()
	aboutItem := systray.AddMenuItem("About PlanPatrol", "About this application")
	quitItem := systray.AddMenuItem("Quit", "Quit PlanPatrol")

	go func() {
		for {
			select {
			case i := <-planSelected:
				for j := range items {
					if j == i {
						items[j].Check()
					} else {
						items[j].Uncheck()
					}
				}
				if err := setActivePlan(plans[i].GUID); err != nil {
					items[i].Uncheck()
					for _, plan := range plans {
						if plan.GUID == getActivePlan() {
							for j, item := range items {
								if plans[j].GUID == plan.GUID {
									item.Check()
								}
							}
						}
					}
					showError("Failed to switch power plan.\nTry running as Administrator.")
				} else {
					planName := plans[i].Name
					systray.SetTooltip("PlanPatrol - " + planName)
					showNotification("PlanPatrol", "Switched to " + planName)
				}
			case <-aboutItem.ClickedCh:
				showAbout()
			case <-quitItem.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {}

func getPowerPlans() []PowerPlan {
	out, err := hiddenCmd("powercfg", "/list").Output()
	if err != nil {
		return nil
	}

	re := regexp.MustCompile(`Power Scheme GUID: ([0-9a-f\-]+) +\((.*?)\)`)
	lines := strings.Split(string(out), "\n")
	var plans []PowerPlan

	for _, line := range lines {
		matches := re.FindStringSubmatch(line)
		if len(matches) == 3 {
			plans = append(plans, PowerPlan{
				GUID: matches[1],
				Name: matches[2],
			})
		}
	}
	return plans
}

func getActivePlan() string {
	out, err := hiddenCmd("powercfg", "/getactivescheme").Output()
	if err != nil {
		return ""
	}

	re := regexp.MustCompile(`Power Scheme GUID: ([0-9a-f\-]+)`)
	matches := re.FindStringSubmatch(string(out))
	if len(matches) == 2 {
		return matches[1]
	}
	return ""
}

func setActivePlan(guid string) error {
	return hiddenCmd("powercfg", "/setactive", guid).Run()
}

func hiddenCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

func showAbout() {
	msg := fmt.Sprintf("PlanPatrol %s\n\nA lightweight Windows system tray utility\nfor managing power plans.\n\nBuilt with Go.", version)

	hIcon := loadIconFromBytes(mainIcon)
	if hIcon == 0 {
		hIcon = loadIconFromBytes(appIcon)
	}
	if hIcon == 0 {
		messageBox("About PlanPatrol", msg)
		return
	}
	defer func() {
		user32 := syscall.NewLazyDLL("user32.dll")
		destroyIcon := user32.NewProc("DestroyIcon")
		destroyIcon.Call(hIcon)
	}()

	showAboutDialog(hIcon, "About PlanPatrol", msg)
}

func loadIconFromBytes(data []byte) uintptr {
	if len(data) == 0 {
		return 0
	}

	user32 := syscall.NewLazyDLL("user32.dll")

	lookupIcon := user32.NewProc("LookupIconIdFromDirectoryEx")
	createIcon := user32.NewProc("CreateIconFromResourceEx")

	offset, _, _ := lookupIcon.Call(
		uintptr(unsafe.Pointer(&data[0])),
		1,
		0,
		0,
		0,
	)

	if offset == 0 {
		return 0
	}

	dataPtr := uintptr(unsafe.Pointer(&data[0])) + offset
	remainingSize := uintptr(len(data)) - offset

	hIcon, _, _ := createIcon.Call(
		dataPtr,
		remainingSize,
		1,
		0x00030000,
		0,
		0,
		0,
	)

	return hIcon
}

// Window styles
const (
	_wsOverlapped   = 0x00000000
	_wsCaption      = 0x00C00000
	_wsSysMenu      = 0x00080000
	_wsVisible      = 0x10000000
	_wsChild        = 0x40000000
	_ssIcon         = 0x00000003
	_ssLeft         = 0x00000200
	_bsDefPushBtn   = 0x00000001
	_wsExDlgModal   = 0x00000001
	_cwUsedDefault  = 0x80000000
	_wmClose        = 0x0010
	_wmDestroy      = 0x0002
	_wmCommand      = 0x0111
	_wmCtlColorStatic = 0x0083
	_stmSetIcon     = 0x0170
	_bnClicked      = 0
	_swpNoSize      = 0x0001
	_swpNoZOrder    = 0x0004
	_smCxScreen     = 0
	_smCyScreen     = 1
	_dlgWidth       = 400
	_dlgHeight      = 200
	_colorWindow    = 5
	_iconSize       = 32
)

func aboutWndProc(hWnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case _wmClose:
		user32 := syscall.NewLazyDLL("user32.dll")
		destroyWindow := user32.NewProc("DestroyWindow")
		destroyWindow.Call(hWnd)
		return 0
	case _wmDestroy:
		user32 := syscall.NewLazyDLL("user32.dll")
		postQuitMessage := user32.NewProc("PostQuitMessage")
		postQuitMessage.Call(0)
		return 0
	case _wmCommand:
		if lParam != 0 {
			user32 := syscall.NewLazyDLL("user32.dll")
			destroyWindow := user32.NewProc("DestroyWindow")
			destroyWindow.Call(hWnd)
		}
		return 0
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	defWndProc := user32.NewProc("DefWindowProcW")
	ret, _, _ := defWndProc.Call(hWnd, uintptr(msg), wParam, lParam)
	return ret
}

func showAboutDialog(hIcon uintptr, title, text string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	text = strings.ReplaceAll(text, "\n", "\r\n")

	user32 := syscall.NewLazyDLL("user32.dll")
	getModHandle := user32.NewProc("GetModuleHandleW")
	regClassEx := user32.NewProc("RegisterClassExW")
	createWinEx := user32.NewProc("CreateWindowExW")
	getMessage := user32.NewProc("GetMessageW")
	translateMsg := user32.NewProc("TranslateMessage")
	dispatchMsg := user32.NewProc("DispatchMessageW")
	showWin := user32.NewProc("ShowWindow")
	updateWin := user32.NewProc("UpdateWindow")
	sendMsg := user32.NewProc("SendMessageW")
	getSysMetrics := user32.NewProc("GetSystemMetrics")
	setWinPos := user32.NewProc("SetWindowPos")

	hInst, _, _ := getModHandle.Call(0)

	className := syscall.StringToUTF16Ptr("PlanPatrolAboutClass")

	type WNDCLASSEXW struct {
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

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(aboutWndProc),
		HInstance:     hInst,
		HIcon:         hIcon,
		HbrBackground: _colorWindow + 1,
		LpszClassName: className,
	}
	regClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	titlePtr := syscall.StringToUTF16Ptr(title)

	hWnd, _, _ := createWinEx.Call(
		_wsExDlgModal,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(titlePtr)),
		_wsCaption|_wsSysMenu,
		_cwUsedDefault,
		_cwUsedDefault,
		_dlgWidth,
		_dlgHeight,
		0, 0, hInst, 0,
	)

	if hWnd == 0 {
		return
	}

	staticCls := syscall.StringToUTF16Ptr("STATIC")

	hWndIcon, _, _ := createWinEx.Call(
		0,
		uintptr(unsafe.Pointer(staticCls)),
		0,
		_ssIcon|_wsVisible|_wsChild,
		20, 20, _iconSize, _iconSize,
		hWnd, 100, hInst, 0,
	)

	textPtr := syscall.StringToUTF16Ptr(text)

	createWinEx.Call(
		0,
		uintptr(unsafe.Pointer(staticCls)),
		uintptr(unsafe.Pointer(textPtr)),
		_ssLeft|_wsVisible|_wsChild,
		65, 20, _dlgWidth-85, 120,
		hWnd, 101, hInst, 0,
	)

	btnCls := syscall.StringToUTF16Ptr("BUTTON")
	okText := syscall.StringToUTF16Ptr("OK")

	createWinEx.Call(
		0,
		uintptr(unsafe.Pointer(btnCls)),
		uintptr(unsafe.Pointer(okText)),
		_bsDefPushBtn|_wsVisible|_wsChild,
		(_dlgWidth-80)/2, _dlgHeight-60, 80, 28,
		hWnd, 102, hInst, 0,
	)

	screenW, _, _ := getSysMetrics.Call(_smCxScreen)
	screenH, _, _ := getSysMetrics.Call(_smCyScreen)

	x := int(screenW/2) - _dlgWidth/2
	y := int(screenH/2) - _dlgHeight/2

	setWinPos.Call(hWnd, 0, uintptr(x), uintptr(y), 0, 0, _swpNoSize|_swpNoZOrder)

	showWin.Call(hWnd, 1)
	updateWin.Call(hWnd)

	if hWndIcon != 0 {
		sendMsg.Call(hWndIcon, _stmSetIcon, hIcon, 0)
	}

	type MSG struct {
		HWnd    uintptr
		Message uint32
		_       uint32
		WParam  uintptr
		LParam  uintptr
		Time    uint32
		PtX     int32
		PtY     int32
	}

	for {
		var msg MSG
		ret, _, _ := getMessage.Call(
			uintptr(unsafe.Pointer(&msg)),
			0, 0, 0,
		)
		if ret == 0 {
			break
		}
		translateMsg.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

var (
	notifyOnce sync.Once
	notifyHWnd uintptr
)

func notifyWndProc(hWnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	user32 := syscall.NewLazyDLL("user32.dll")
	ret, _, _ := user32.NewProc("DefWindowProcW").Call(hWnd, uintptr(msg), wParam, lParam)
	return ret
}

func initNotifyWindow() {
	user32 := syscall.NewLazyDLL("user32.dll")
	hInst, _, _ := user32.NewProc("GetModuleHandleW").Call(0)

	className := syscall.StringToUTF16Ptr("PlanPatrolNotifyClass")

	type wcx struct {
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

	wc := wcx{
		CbSize:        uint32(unsafe.Sizeof(wcx{})),
		LpfnWndProc:   syscall.NewCallback(notifyWndProc),
		HInstance:     hInst,
		LpszClassName: className,
	}

	user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))

	notifyHWnd, _, _ = user32.NewProc("CreateWindowExW").Call(
		0,
		uintptr(unsafe.Pointer(className)),
		0, 0,
		0, 0, 0, 0,
		^uintptr(2),
		0, hInst, 0,
	)
}

func showNotification(title, message string) {
	if title == "" || message == "" {
		return
	}

	notifyOnce.Do(initNotifyWindow)
	if notifyHWnd == 0 {
		return
	}

	user32 := syscall.NewLazyDLL("user32.dll")
	shell32 := syscall.NewLazyDLL("shell32.dll")

	loadIcon := user32.NewProc("LoadIconW")
	notify := shell32.NewProc("Shell_NotifyIconW")

	hIcon, _, _ := loadIcon.Call(0, 32516)

	type NOTIFYICONDATAW struct {
		cbSize           uint32
		hWnd             uintptr
		uID              uint32
		uFlags           uint32
		uCallbackMessage uint32
		hIcon            uintptr
		szTip            [128]uint16
		dwState          uint32
		dwStateMask      uint32
		szInfo           [256]uint16
		uTimeout         uint32
		szInfoTitle      [64]uint16
		dwInfoFlags      uint32
		guidItem         syscall.GUID
		hBalloonIcon     uintptr
	}

	var nid NOTIFYICONDATAW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = notifyHWnd
	nid.uID = 1
	nid.uFlags = 0x10
	nid.hIcon = hIcon
	nid.uTimeout = 3000
	nid.dwInfoFlags = 0x01

	t := utf16.Encode([]rune(title))
	copy(nid.szInfoTitle[:], t)

	m := utf16.Encode([]rune(message))
	copy(nid.szInfo[:], m)

	notify.Call(0, uintptr(unsafe.Pointer(&nid)))
	notify.Call(2, uintptr(unsafe.Pointer(&nid)))
}

func showError(msg string) {
	messageBox("PlanPatrol", msg)
}

func messageBox(title, message string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	proc.Call(
		0,
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(message))),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(title))),
		0,
	)
}

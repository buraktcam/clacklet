//go:build windows

package main

import (
	_ "embed"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unsafe"
)

//go:embed web/icon.ico
var iconBytes []byte

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassExW        = user32.NewProc("RegisterClassExW")
	pCreateWindowExW         = user32.NewProc("CreateWindowExW")
	pDefWindowProcW          = user32.NewProc("DefWindowProcW")
	pDestroyWindow           = user32.NewProc("DestroyWindow")
	pGetMessageW             = user32.NewProc("GetMessageW")
	pTranslateMessage        = user32.NewProc("TranslateMessage")
	pDispatchMessageW        = user32.NewProc("DispatchMessageW")
	pPostQuitMessage         = user32.NewProc("PostQuitMessage")
	pPostMessageW            = user32.NewProc("PostMessageW")
	pRegisterRawInputDevices = user32.NewProc("RegisterRawInputDevices")
	pGetRawInputData         = user32.NewProc("GetRawInputData")
	pMapVirtualKeyW          = user32.NewProc("MapVirtualKeyW")
	pGetAsyncKeyState        = user32.NewProc("GetAsyncKeyState")
	pSetTimer                = user32.NewProc("SetTimer")
	pLoadImageW              = user32.NewProc("LoadImageW")
	pLoadIconW               = user32.NewProc("LoadIconW")
	pCreatePopupMenu         = user32.NewProc("CreatePopupMenu")
	pAppendMenuW             = user32.NewProc("AppendMenuW")
	pTrackPopupMenu          = user32.NewProc("TrackPopupMenu")
	pDestroyMenu             = user32.NewProc("DestroyMenu")
	pGetCursorPos            = user32.NewProc("GetCursorPos")
	pSetForegroundWindow     = user32.NewProc("SetForegroundWindow")
	pMessageBoxW             = user32.NewProc("MessageBoxW")
	pRegisterWindowMessageW  = user32.NewProc("RegisterWindowMessageW")
	pOpenClipboard           = user32.NewProc("OpenClipboard")
	pEmptyClipboard          = user32.NewProc("EmptyClipboard")
	pSetClipboardData        = user32.NewProc("SetClipboardData")
	pCloseClipboard          = user32.NewProc("CloseClipboard")
	pGetKeyboardLayout       = user32.NewProc("GetKeyboardLayout")
	pGetSystemMetrics        = user32.NewProc("GetSystemMetrics")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pCreateMutexW     = kernel32.NewProc("CreateMutexW")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pGlobalFree       = kernel32.NewProc("GlobalFree")
	pRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")

	pShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	pShellExecuteW    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy        = 0x0002
	wmClose          = 0x0010
	wmNull           = 0x0000
	wmInput          = 0x00FF
	wmTimer          = 0x0113
	wmPowerBroadcast = 0x0218
	wmApp            = 0x8000
	wmTray           = wmApp + 1
	wmLButtonUp      = 0x0202
	wmRButtonUp      = 0x0205
	wmContextMenu    = 0x007B

	pbtResumeAutomatic = 0x12
	pbtResumeSuspend   = 0x07

	ridInput        = 0x10000003
	rimTypeKeyboard = 1
	ridevInputSink  = 0x00000100
	riKeyBreak      = 0x01
	riKeyE0         = 0x02
	riKeyE1         = 0x04
	mapvkVkToChar   = 2
	mapvkVscToVkEx  = 3

	nimAdd     = 0
	nimModify  = 1
	nimDelete  = 2
	nifMessage = 0x01
	nifIcon    = 0x02
	nifTip     = 0x04
	nifInfo    = 0x10
	niifInfo   = 0x01

	mfString       = 0x0000
	mfSeparator    = 0x0800
	tpmRightButton = 0x0002
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	cmdSettings    = 1
	cmdCopyOverlay = 2
	cmdOpenOverlay = 3
	cmdQuit        = 9

	mbOK        = 0x0000
	mbIconError = 0x0010
	mbIconInfo  = 0x0040

	errorAlreadyExists = 183
	reconcileTimerID   = 1
)

type wndClassEx struct {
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

type point struct{ X, Y int32 }

type msgT struct {
	Hwnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       point
	LPrivate uint32
}

type rawInputDevice struct {
	UsagePage uint16
	Usage     uint16
	Flags     uint32
	Target    uintptr
}

type rawInputHeader struct {
	Type   uint32
	Size   uint32
	Device uintptr
	WParam uintptr
}

type rawKeyboard struct {
	MakeCode         uint16
	Flags            uint16
	Reserved         uint16
	VKey             uint16
	Message          uint32
	ExtraInformation uint32
}

type rawInputKeyboard struct {
	Header   rawInputHeader
	Keyboard rawKeyboard
	_        [16]byte // RAWINPUT is a union; leave room for larger members
}

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

var (
	theApp         *App
	mainHwnd       uintptr
	trayIcon       uintptr
	taskbarCreated uintptr
	keyVK          map[string]uintptr
)

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func copyU16(dst []uint16, s string) {
	src := syscall.StringToUTF16(s)
	if len(src) > len(dst) {
		src = src[:len(dst)]
		src[len(src)-1] = 0
	}
	copy(dst, src)
}

func messageBox(text string, flags uintptr) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16("Clacklet"))), flags)
}

func openURL(url string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(url))), 0, 0, 1)
}

func runPlatform(app *App) {
	runtime.LockOSThread()
	theApp = app

	// Second launch: show the settings of the running copy and exit.
	_, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(u16("Local\\clacklet_single"))))
	if errno, ok := err.(syscall.Errno); ok && errno == errorAlreadyExists {
		openURL(app.SettingsURL())
		return
	}

	l, lerr := app.Listen()
	if lerr != nil {
		messageBox("Port "+itoa(app.port)+" kullanımda, uygulama başlatılamadı.\n\n"+
			"config.json içindeki \"port\" değerini değiştirip tekrar deneyin.\n\n"+app.store.path, mbOK|mbIconError)
		return
	}

	keyVK = map[string]uintptr{}
	for _, k := range catalog {
		keyVK[k.ID] = scanToVK(k.Scan, k.E0)
	}

	hInst, _, _ := pGetModuleHandleW.Call(0)
	className := u16("ClackletWindow")
	wc := wndClassEx{
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     hInst,
		LpszClassName: className,
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		messageBox("Pencere sınıfı oluşturulamadı.", mbOK|mbIconError)
		return
	}
	// A hidden top-level window: receives raw input, tray callbacks and the
	// TaskbarCreated broadcast (Explorer restart).
	hwnd, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("Clacklet"))), 0, 0, 0, 0, 0, 0, 0, hInst, 0)
	if hwnd == 0 {
		messageBox("Pencere oluşturulamadı.", mbOK|mbIconError)
		return
	}
	mainHwnd = hwnd
	// Started after mainHwnd is set, so the goroutine can post to the window.
	go func() {
		if err := app.Serve(l); err != nil {
			messageBox("Overlay sunucusu durdu, Clacklet kapanacak:\n\n"+err.Error(), mbOK|mbIconError)
			pPostMessageW.Call(hwnd, wmClose, 0, 0)
		}
	}()
	taskbarCreated, _, _ = pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(u16("TaskbarCreated"))))

	// Keyboard raw input, delivered even while a game has focus.
	dev := rawInputDevice{UsagePage: 0x01, Usage: 0x06, Flags: ridevInputSink, Target: hwnd}
	if r, _, _ := pRegisterRawInputDevices.Call(uintptr(unsafe.Pointer(&dev)), 1, unsafe.Sizeof(dev)); r == 0 {
		messageBox("Klavye dinlenemiyor (RegisterRawInputDevices başarısız).", mbOK|mbIconError)
		return
	}
	pSetTimer.Call(hwnd, reconcileTimerID, 250, 0)

	trayIcon = loadIcon()
	addTray(true)

	var m msgT
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// loadIcon returns the tray-sized Clacklet icon: from the exe's own
// resources first, then from the embedded .ico, then the Windows default.
func loadIcon() uintptr {
	cx, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON
	cy, _, _ := pGetSystemMetrics.Call(50) // SM_CYSMICON
	hInst, _, _ := pGetModuleHandleW.Call(0)
	// IMAGE_ICON=1; resource ID 1 is the icon group written by tools/make_syso.py
	if h, _, _ := pLoadImageW.Call(hInst, 1, 1, cx, cy, 0); h != 0 {
		return h
	}
	path := filepath.Join(os.TempDir(), "clacklet.ico")
	if err := os.WriteFile(path, iconBytes, 0o644); err == nil {
		// LR_LOADFROMFILE=0x10
		if h, _, _ := pLoadImageW.Call(0, uintptr(unsafe.Pointer(u16(path))), 1, cx, cy, 0x10); h != 0 {
			return h
		}
	}
	h, _, _ := pLoadIconW.Call(0, 32512) // IDI_APPLICATION
	return h
}

func addTray(balloon bool) {
	var nid notifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = mainHwnd
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmTray
	nid.HIcon = trayIcon
	copyU16(nid.SzTip[:], "Clacklet by buto")
	pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	if balloon {
		nid.UFlags = nifInfo
		nid.DwInfoFlags = niifInfo
		copyU16(nid.SzInfoTitle[:], "Clacklet çalışıyor")
		copyU16(nid.SzInfo[:], "OBS overlay adresi: "+theApp.OverlayURL()+"\nMenü için simgeye sağ tıkla.")
		pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
	}
}

func removeTray() {
	var nid notifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = mainHwnd
	nid.UID = 1
	pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func showMenu(hwnd uintptr) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	add := func(id uintptr, text string) {
		pAppendMenuW.Call(menu, mfString, id, uintptr(unsafe.Pointer(u16(text))))
	}
	add(cmdSettings, "Ayarları aç")
	add(cmdCopyOverlay, "Overlay adresini kopyala")
	add(cmdOpenOverlay, "Overlay'i tarayıcıda aç")
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	add(cmdQuit, "Çıkış")

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmNoNotify|tpmReturnCmd,
		uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	pPostMessageW.Call(hwnd, wmNull, 0, 0)

	switch cmd {
	case cmdSettings:
		openURL(theApp.SettingsURL())
	case cmdCopyOverlay:
		if copyToClipboard(hwnd, theApp.OverlayURL()) {
			var nid notifyIconData
			nid.CbSize = uint32(unsafe.Sizeof(nid))
			nid.HWnd = mainHwnd
			nid.UID = 1
			nid.UFlags = nifInfo
			nid.DwInfoFlags = niifInfo
			copyU16(nid.SzInfoTitle[:], "Kopyalandı")
			copyU16(nid.SzInfo[:], theApp.OverlayURL())
			pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
		}
	case cmdOpenOverlay:
		openURL(theApp.OverlayURL())
	case cmdQuit:
		pDestroyWindow.Call(hwnd)
	}
}

func copyToClipboard(hwnd uintptr, text string) bool {
	data := syscall.StringToUTF16(text)
	size := uintptr(len(data) * 2)
	if r, _, _ := pOpenClipboard.Call(hwnd); r == 0 {
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	h, _, _ := pGlobalAlloc.Call(0x0002, size) // GMEM_MOVEABLE
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return false
	}
	pRtlMoveMemory.Call(p, uintptr(unsafe.Pointer(&data[0])), size)
	pGlobalUnlock.Call(h)
	if r, _, _ := pSetClipboardData.Call(13, h); r == 0 { // CF_UNICODETEXT
		pGlobalFree.Call(h)
		return false
	}
	return true
}

func scanToVK(scan uint16, e0 bool) uintptr {
	code := uintptr(scan)
	if e0 {
		code |= 0xE000
	}
	vk, _, _ := pMapVirtualKeyW.Call(code, mapvkVscToVkEx)
	return vk
}

// layoutLabel names character keys after the active keyboard layout, so a
// Turkish Q keyboard shows Ğ Ü Ş İ Ö Ç on the right keys.
func layoutLabel(k *CatalogKey) string {
	hkl, _, _ := pGetKeyboardLayout.Call(0)
	turkish := hkl&0xFFFF == 0x041F
	if k.ID == "AltRight" && turkish {
		return "AltGr"
	}
	if !k.Char {
		return ""
	}
	vk := scanToVK(k.Scan, k.E0)
	if vk == 0 {
		return ""
	}
	ch, _, _ := pMapVirtualKeyW.Call(vk, mapvkVkToChar)
	ch &= 0x7FFFFFFF // dead keys have the top bit set
	if ch <= 32 || ch == 127 {
		return ""
	}
	s := string(rune(ch))
	if turkish {
		return strings.ToUpperSpecial(unicode.TurkishCase, s)
	}
	return strings.ToUpper(s)
}

func handleRawInput(lParam uintptr) {
	var ri rawInputKeyboard
	size := uint32(unsafe.Sizeof(ri))
	r, _, _ := pGetRawInputData.Call(lParam, ridInput, uintptr(unsafe.Pointer(&ri)),
		uintptr(unsafe.Pointer(&size)), unsafe.Sizeof(ri.Header))
	if int32(r) <= 0 || ri.Header.Type != rimTypeKeyboard {
		return
	}
	kb := ri.Keyboard
	if kb.Flags&riKeyE1 != 0 || kb.MakeCode == 0 || kb.MakeCode == 0xFF {
		return // Pause key sequence or keyboard overrun
	}
	k := catalogLookup(kb.MakeCode, kb.Flags&riKeyE0 != 0)
	if k == nil || !theApp.keys.Tracked(k.ID) {
		return // keys that are not selected are dropped right here
	}
	theApp.keys.Set(k.ID, kb.Flags&riKeyBreak == 0, time.Now())
}

func osKeyDown(id string) bool {
	vk := keyVK[id]
	if vk == 0 {
		return true // unknown mapping: never force-release
	}
	r, _, _ := pGetAsyncKeyState.Call(vk)
	return r&0x8000 != 0
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmInput:
		handleRawInput(lParam)
	case wmTimer:
		if wParam == reconcileTimerID {
			theApp.keys.Reconcile(osKeyDown, time.Now())
		}
		return 0
	case wmPowerBroadcast:
		if wParam == pbtResumeAutomatic || wParam == pbtResumeSuspend {
			theApp.keys.ReleaseAll()
		}
	case wmTray:
		switch lParam & 0xFFFF {
		case wmLButtonUp:
			openURL(theApp.SettingsURL())
		case wmRButtonUp, wmContextMenu:
			showMenu(hwnd)
		}
		return 0
	case wmDestroy:
		removeTray()
		pPostQuitMessage.Call(0)
		return 0
	default:
		if taskbarCreated != 0 && msg == taskbarCreated {
			addTray(false)
			return 0
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

//go:build windows

package main

import (
	"runtime"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	kernel32DLL      = syscall.NewLazyDLL("kernel32.dll")
	user32DLL        = syscall.NewLazyDLL("user32.dll")
	shell32DLL       = syscall.NewLazyDLL("shell32.dll")
	procGetModuleH   = kernel32DLL.NewProc("GetModuleHandleW")
	procRegisterCls  = user32DLL.NewProc("RegisterClassExW")
	procCreateWnd    = user32DLL.NewProc("CreateWindowExW")
	procDefWndProc   = user32DLL.NewProc("DefWindowProcW")
	procGetMessage   = user32DLL.NewProc("GetMessageW")
	procTranslateMsg = user32DLL.NewProc("TranslateMessage")
	procDispatchMsg  = user32DLL.NewProc("DispatchMessageW")
	procPostQuitMsg  = user32DLL.NewProc("PostQuitMessage")
	procPostMessage  = user32DLL.NewProc("PostMessageW")
	procLoadIcon     = user32DLL.NewProc("LoadIconW")
	procShellNotify  = shell32DLL.NewProc("Shell_NotifyIconW")
)

const (
	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifIcon = 0x00000002
	nifTip  = 0x00000004
	nifInfo = 0x00000010

	niifInfo      = 0x00000001
	niifUser      = 0x00000004
	niifLargeIcon = 0x00000020

	wmClose = 0x0010
	wmApp   = 0x8000
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type notifyIconDataW struct {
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
	uTimeoutOrVer    uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         winGUID
	hBalloonIcon     uintptr
}

type winMsg struct {
	hWnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
}

var (
	trayMu    sync.Mutex
	trayHwnd  uintptr
	trayIcon  uintptr
	trayReady bool
)

func copyUTF16(dst []uint16, s string) {
	u := utf16.Encode([]rune(s))
	maxLen := len(dst) - 1
	if len(u) > maxLen {
		u = u[:maxLen]
	}
	copy(dst, u)
	dst[len(u)] = 0
}

func initNotifier() {
	readyCh := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hInst, _, _ := procGetModuleH.Call(0)
		className, _ := syscall.UTF16PtrFromString("ChronoGlowTrayWnd")

		wndProc := syscall.NewCallback(func(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
			if msg == wmClose {
				procPostQuitMsg.Call(0)
				return 0
			}
			r, _, _ := procDefWndProc.Call(hwnd, uintptr(msg), wParam, lParam)
			return r
		})

		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   wndProc,
			hInstance:     hInst,
			lpszClassName: className,
		}
		procRegisterCls.Call(uintptr(unsafe.Pointer(&wc)))

		titlePtr, _ := syscall.UTF16PtrFromString("禪悅拾光 | ChronoGlow")
		hwnd, _, _ := procCreateWnd.Call(
			0,
			uintptr(unsafe.Pointer(className)),
			uintptr(unsafe.Pointer(titlePtr)),
			0,
			0, 0, 0, 0,
			0, 0, hInst, 0,
		)

		// Load embedded icon resource ID 1, fallback to default application icon (32512)
		hIcon, _, _ := procLoadIcon.Call(hInst, 1)
		if hIcon == 0 {
			hIcon, _, _ = procLoadIcon.Call(0, 32512)
		}

		if hwnd != 0 {
			var nid notifyIconDataW
			nid.cbSize = uint32(unsafe.Sizeof(nid))
			nid.hWnd = hwnd
			nid.uID = 1
			nid.uFlags = nifIcon | nifTip
			nid.hIcon = hIcon
			copyUTF16(nid.szTip[:], "禪悅拾光 | ChronoGlow")

			procShellNotify.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))

			trayMu.Lock()
			trayHwnd = hwnd
			trayIcon = hIcon
			trayReady = true
			trayMu.Unlock()
		}

		close(readyCh)

		var m winMsg
		for {
			ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			procTranslateMsg.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	<-readyCh
}

func sendNativeNotification(title, body string) {
	trayMu.Lock()
	defer trayMu.Unlock()
	if !trayReady || trayHwnd == 0 {
		return
	}

	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = trayHwnd
	nid.uID = 1
	nid.uFlags = nifInfo | nifIcon | nifTip
	nid.hIcon = trayIcon
	nid.hBalloonIcon = trayIcon
	nid.dwInfoFlags = niifUser | niifLargeIcon
	if trayIcon == 0 {
		nid.dwInfoFlags = niifInfo
	}
	copyUTF16(nid.szTip[:], "禪悅拾光 | ChronoGlow")
	copyUTF16(nid.szInfoTitle[:], title)
	copyUTF16(nid.szInfo[:], body)

	procShellNotify.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func cleanupNotifier() {
	trayMu.Lock()
	hwnd := trayHwnd
	ready := trayReady
	trayReady = false
	trayHwnd = 0
	trayMu.Unlock()

	if ready && hwnd != 0 {
		var nid notifyIconDataW
		nid.cbSize = uint32(unsafe.Sizeof(nid))
		nid.hWnd = hwnd
		nid.uID = 1
		procShellNotify.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
		procPostMessage.Call(hwnd, wmClose, 0, 0)
	}
}

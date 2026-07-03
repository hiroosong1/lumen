//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"syscall"
	"unsafe"
)

const (
	WM_APP      = 0x8000
	WM_TRAYICON = WM_APP + 1
	WM_COMMAND  = 0x0111
	IDM_TOGGLE  = 1001
	IDM_EDIT    = 1002
	IDM_PROXY   = 1003
	IDM_EXIT    = 1004
)

var (
	modShell32 = syscall.NewLazyDLL("shell32.dll")
	modUser32  = syscall.NewLazyDLL("user32.dll")
	modKernel  = syscall.NewLazyDLL("kernel32.dll")

	pShellNotify   = modShell32.NewProc("Shell_NotifyIconW")
	pCreateWindow  = modUser32.NewProc("CreateWindowExW")
	pDefWindow     = modUser32.NewProc("DefWindowProcW")
	pRegisterClass = modUser32.NewProc("RegisterClassExW")
	pLoadIcon      = modUser32.NewProc("LoadIconW")
	pGetMessage    = modUser32.NewProc("GetMessageW")
	pTranslate     = modUser32.NewProc("TranslateMessage")
	pDispatch      = modUser32.NewProc("DispatchMessageW")
	pPostQuit      = modUser32.NewProc("PostQuitMessage")
	pCreateMenu    = modUser32.NewProc("CreatePopupMenu")
	pAppendMenu    = modUser32.NewProc("AppendMenuW")
	pTrackPopup    = modUser32.NewProc("TrackPopupMenu")
	pSetForeground = modUser32.NewProc("SetForegroundWindow")
	pGetModule     = modKernel.NewProc("GetModuleHandleW")
)

type NOTIFYICONDATA struct {
	CbSize           uint32
	HWnd             syscall.Handle
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            syscall.Handle
	SzTip            [128]uint16
}

type WNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     syscall.Handle
	HIcon         syscall.Handle
	HCursor       syscall.Handle
	HbrBackground syscall.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       syscall.Handle
}

type MSG struct {
	HWnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      [2]int32
}

var hwnd syscall.Handle

func runTray() {
	className, _ := syscall.UTF16PtrFromString("LumenTray")
	wc := WNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEX{})),
		LpfnWndProc:   syscall.NewCallback(wndProc),
		LpszClassName: className,
	}
	modHandle, _, _ := pGetModule.Call(0)
	wc.HInstance = syscall.Handle(modHandle)
	pRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))

	winName, _ := syscall.UTF16PtrFromString("Lumen")
	h, _, _ := pCreateWindow.Call(0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(winName)),
		0, 0, 0, 0, 0, 0, 0, 0, 0)
	hwnd = syscall.Handle(h)

	addTrayIcon("Lumen - 未连接")

	var msg MSG
	for {
		ret, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 {
			break
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func wndProc(h syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_TRAYICON:
		if lParam == 0x0205 || lParam == 0x0204 {
			showMenu()
		}
	case WM_COMMAND:
		switch wParam {
		case IDM_TOGGLE:
			if running {
				stopProxy()
			} else {
				startProxy()
			}
		case IDM_EDIT:
			exec.Command("notepad.exe", configPath).Start()
		case IDM_PROXY:
			exec.Command("cmd", "/c", "start", "ms-settings:network-proxy").Start()
		case IDM_EXIT:
			if running {
				stopProxy()
			}
			removeTrayIcon()
			pPostQuit.Call(0)
		}
		return 0
	}
	r, _, _ := pDefWindow.Call(uintptr(h), uintptr(msg), wParam, lParam)
	return r
}

func showMenu() {
	menu, _, _ := pCreateMenu.Call()
	label := "启动代理"
	if running {
		label = "停止代理"
	}
	l1, _ := syscall.UTF16PtrFromString(label)
	l2, _ := syscall.UTF16PtrFromString("编辑配置")
	l3, _ := syscall.UTF16PtrFromString("打开系统代理设置")
	l4, _ := syscall.UTF16PtrFromString("退出")
	pAppendMenu.Call(menu, 0, IDM_TOGGLE, uintptr(unsafe.Pointer(l1)))
	pAppendMenu.Call(menu, 0, IDM_EDIT, uintptr(unsafe.Pointer(l2)))
	pAppendMenu.Call(menu, 0, IDM_PROXY, uintptr(unsafe.Pointer(l3)))
	pAppendMenu.Call(menu, 0x800, 0, 0) // separator
	pAppendMenu.Call(menu, 0, IDM_EXIT, uintptr(unsafe.Pointer(l4)))
	pSetForeground.Call(uintptr(hwnd))
	pTrackPopup.Call(menu, 0x0180, 0, 0, 0, uintptr(hwnd), 0)
}

func addTrayIcon(tip string) {
	icon, _, _ := pLoadIcon.Call(0, 32512)
	var nid NOTIFYICONDATA
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	nid.UFlags = 0x07 // NIF_MESSAGE | NIF_ICON | NIF_TIP
	nid.UCallbackMessage = WM_TRAYICON
	nid.HIcon = syscall.Handle(icon)
	t, _ := syscall.UTF16FromString(tip)
	copy(nid.SzTip[:], t)
	pShellNotify.Call(0, uintptr(unsafe.Pointer(&nid))) // NIM_ADD
}

func removeTrayIcon() {
	var nid NOTIFYICONDATA
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	pShellNotify.Call(2, uintptr(unsafe.Pointer(&nid))) // NIM_DELETE
}

func updateTrayTip(tip string) {
	var nid NOTIFYICONDATA
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	nid.UFlags = 0x04 // NIF_TIP
	t, _ := syscall.UTF16FromString(tip)
	copy(nid.SzTip[:], t)
	pShellNotify.Call(1, uintptr(unsafe.Pointer(&nid))) // NIM_MODIFY
}

func msgBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	modUser32.NewProc("MessageBoxW").Call(0,
		uintptr(unsafe.Pointer(m)),
		uintptr(unsafe.Pointer(t)),
		0x40)
}

var _ = fmt.Sprintf

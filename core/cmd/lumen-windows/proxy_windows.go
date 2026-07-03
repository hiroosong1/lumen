//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

func setSystemProxy(port int) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.ALL_ACCESS)
	if err != nil {
		return
	}
	defer k.Close()

	k.SetDWordValue("ProxyEnable", 1)
	k.SetStringValue("ProxyServer", fmt.Sprintf("127.0.0.1:%d", port))

	refreshProxySettings()
}

func clearSystemProxy() {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.ALL_ACCESS)
	if err != nil {
		return
	}
	defer k.Close()

	k.SetDWordValue("ProxyEnable", 0)

	refreshProxySettings()
}

var modWininet = syscall.NewLazyDLL("wininet.dll")

func refreshProxySettings() {
	internetSetOption := modWininet.NewProc("InternetSetOptionW")
	internetSetOption.Call(0, 39, 0, 0) // INTERNET_OPTION_SETTINGS_CHANGED
	internetSetOption.Call(0, 37, 0, 0) // INTERNET_OPTION_REFRESH
}

func MessageBox(title, text string) {
	titleUTF16, _ := syscall.UTF16PtrFromString(title)
	textUTF16, _ := syscall.UTF16PtrFromString(text)
	procMessageBox := modUser32.NewProc("MessageBoxW")
	procMessageBox.Call(0, uintptr(unsafe.Pointer(textUTF16)), uintptr(unsafe.Pointer(titleUTF16)), 0x00000040)
}

func openProxySettings() {
	exec.Command("cmd", "/c", "start", "ms-settings:network-proxy").Start()
}

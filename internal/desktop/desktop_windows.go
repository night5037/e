package desktop

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

var (
	shellExecute = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	messageBox   = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
)

func openBrowser(url string) error {
	address, err := syscall.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	if err := shellExecute.Find(); err != nil {
		return err
	}
	// A nil verb uses the default browser. SW_SHOWNORMAL displays its window.
	result, _, _ := shellExecute.Call(0, 0, uintptr(unsafe.Pointer(address)), 0, 0, 1)
	if int(result) <= 32 {
		return fmt.Errorf("cannot open the default browser (ShellExecuteW code %d)", int(result))
	}
	return nil
}

// Alert displays a startup error even when the executable has no console.
func Alert(message string) {
	title, _ := syscall.UTF16PtrFromString("RageGPT")
	body, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(message, "\x00", "�"))
	messageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x10)
}

package theme

import (
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"golang.org/x/sys/windows"
)

func setDarkTitleBar(w fyne.Window, dark bool) {
	native, ok := w.(driver.NativeWindow)
	if !ok {
		return
	}
	native.RunNative(func(context any) {
		c, ok := context.(driver.WindowsWindowContext)
		if !ok || c.HWND == 0 {
			return
		}
		var value int32
		if dark {
			value = 1
		}
		// Старі версії Windows не знають цього атрибута — тоді лишається системний колір
		_ = windows.DwmSetWindowAttribute(windows.HWND(c.HWND),
			windows.DWMWA_USE_IMMERSIVE_DARK_MODE, unsafe.Pointer(&value), uint32(unsafe.Sizeof(value)))
	})
}

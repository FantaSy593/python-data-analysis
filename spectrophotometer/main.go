// Обёртка, превращающая spectrophotometer_model.html в самостоятельное
// Windows-приложение (.exe). Использует WebView2 — движок браузера Edge,
// встроенный в Windows 10/11.
//
// Сборка (на любой ОС):
//   GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -o Spectrophotometer.exe
package main

import (
	_ "embed"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
)

//go:embed spectrophotometer_model.html
var page string

func messageBox(title, text string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	proc.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

func main() {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Модель спектрофотометра",
			Width:  1500,
			Height: 950,
			Center: true,
		},
	})
	if w == nil {
		messageBox("Модель спектрофотометра",
			"Не найден компонент Microsoft Edge WebView2.\n\n"+
				"Установите «WebView2 Runtime» с сайта Microsoft:\n"+
				"https://developer.microsoft.com/microsoft-edge/webview2/\n\n"+
				"Либо откройте файл spectrophotometer_model.html в браузере.")
		return
	}
	defer w.Destroy()
	w.SetSize(1500, 950, webview2.HintNone)
	w.SetHtml(page)
	w.Run()
}

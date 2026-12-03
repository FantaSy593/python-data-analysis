// Обёртка, превращающая spectrophotometer_model.html в самостоятельное
// Windows-приложение (.exe). Использует WebView2 — движок браузера Edge,
// встроенный в Windows 10/11.
//
// Сборка (на любой ОС):
//
//	GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -o Spectrophotometer.exe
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

// enableHiDPI сообщает Windows, что программа сама учитывает масштаб экрана.
// Без этого на мониторах 2K/4K с масштабом 125–200 % Windows растягивает
// окно как картинку, и всё выглядит размытым.
func enableHiDPI() {
	user32 := syscall.NewLazyDLL("user32.dll")
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4 (Windows 10 1703+)
	if p := user32.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		if r, _, _ := p.Call(^uintptr(3)); r != 0 {
			return
		}
	}
	// PROCESS_PER_MONITOR_DPI_AWARE = 2 (Windows 8.1+)
	if p := syscall.NewLazyDLL("shcore.dll").NewProc("SetProcessDpiAwareness"); p.Find() == nil {
		if r, _, _ := p.Call(2); r == 0 {
			return
		}
	}
	if p := user32.NewProc("SetProcessDPIAware"); p.Find() == nil {
		p.Call()
	}
}

// systemScale возвращает масштаб экрана (1.0 = 100 %, 1.5 = 150 %).
func systemScale() float64 {
	if p := syscall.NewLazyDLL("user32.dll").NewProc("GetDpiForSystem"); p.Find() == nil {
		if r, _, _ := p.Call(); r > 0 {
			return float64(r) / 96
		}
	}
	return 1
}

func main() {
	enableHiDPI()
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
	k := systemScale()
	w.SetSize(int(1500*k), int(950*k), webview2.HintNone)
	// открыть окно развёрнутым на весь экран (SW_MAXIMIZE = 3)
	syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow").Call(uintptr(w.Window()), 3)
	w.SetHtml(page)
	w.Run()
}

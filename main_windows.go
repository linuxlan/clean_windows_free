package main

import (
	"crypto/rand"
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	webview "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

//go:embed ui/index.html
var page string

//go:embed ui/app.css
var style string

//go:embed ui/app.js
var script string

var user32 = windows.NewLazySystemDLL("user32.dll")

func notice(text string) {
	message, _ := windows.UTF16PtrFromString(text)
	title, _ := windows.UTF16PtrFromString("净盘")
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(title)), 0x10)
}

//go:generate go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64,arm64
func main() {
	windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	admin := windows.GetCurrentProcessToken().IsElevated()
	if admin {
		// Don't inherit per-user WebView2 launch or debugging overrides.
		for _, name := range []string{"WEBVIEW2_BROWSER_EXECUTABLE_FOLDER", "WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "WEBVIEW2_USER_DATA_FOLDER", "WEBVIEW2_PIPE_FOR_SCRIPT_DEBUGGER"} {
			_ = os.Unsetenv(name)
		}
	}
	if v, e := webviewloader.GetInstalledVersion(); e != nil || v == "" {
		notice("启动失败，请安装或修复 Microsoft Edge WebView2 运行时后再试。")
		return
	}
	child := len(os.Args) > 1 && os.Args[1] == adminChild
	exit, note := startAccess(admin, child, requestElevation)
	if exit {
		return
	}
	if child {
		if len(os.Args) != 4 {
			return
		}
		if sid, err := currentSID(); err != nil || sid != os.Args[2] {
			// Never scan a different administrator's private profile.
			os.Exit(differentUserExit)
		}
	}
	title, profile := "净盘 2.2.1 · 普通模式", "WebView2"
	if admin {
		title, profile = "净盘 2.2.1 · 管理员模式", "WebView2-Admin"
	}
	l := locations()
	if l.local == "" || l.system == "" {
		notice("无法定位 Windows 用户目录。")
		return
	}
	s := &session{layout: l, installed: installed, launch: launch,
		state: state{Admin: admin, AccessNote: note, Drives: fixedDrives(), AppData: filepath.Join(l.home, "AppData")},
		open: func(path string) error {
			cmd := exec.Command(filepath.Join(l.system, "explorer.exe"), path)
			if err := cmd.Start(); err != nil {
				return err
			}
			return cmd.Process.Release()
		}}
	metrics := user32.NewProc("GetSystemMetrics")
	width, _, _ := metrics.Call(0)
	height, _, _ := metrics.Call(1)
	dpi := uintptr(96)
	if getDPI := user32.NewProc("GetDpiForSystem"); getDPI.Find() == nil {
		if value, _, _ := getDPI.Call(); value >= 96 {
			dpi = value
		}
	}
	scale := func(px uint) uint { return px * uint(dpi) / 96 }
	view := webview.NewWithOptions(webview.WebViewOptions{
		AutoFocus: true, DataPath: filepath.Join(l.local, "JingPan", profile),
		WindowOptions: webview.WindowOptions{Title: title, IconId: 1, Width: min(scale(1080), uint(width)*95/100), Height: min(scale(840), uint(height)*90/100), Center: true},
	})
	if view == nil {
		notice("无法创建窗口，请检查可用磁盘空间与 WebView2 运行时。")
		return
	}
	defer view.Destroy()
	view.SetSize(int(min(scale(650), uint(width)*95/100)), int(min(scale(490), uint(height)*90/100)), webview.HintMin)
	s.elevate = requestElevation
	s.quit = func() { view.Dispatch(view.Terminate) }
	secret := rand.Text()
	err := view.Bind("diskAction", func(key string, q request) (state, error) {
		if key != secret {
			return state{}, errors.New("会话无效")
		}
		if child && q.Op == "scan" {
			child = false
			if err := signalReady(os.Args[3]); err != nil {
				s.quit()
				return state{}, err
			}
		}
		return s.call(q)
	})
	if err != nil {
		notice(err.Error())
		return
	}
	html := strings.NewReplacer("/*STYLE*/", style, "/*SCRIPT*/", strings.ReplaceAll(script, "__SESSION__", secret)).Replace(page)
	view.SetHtml(html)
	view.Run()
}

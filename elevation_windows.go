package main

import (
	"crypto/rand"
	"errors"
	"os"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// SHELLEXECUTEINFOW for ShellExecuteExW. Use the returned process handle
// to detect startup failure before closing the normal window.
type shellExecuteInfo struct {
	size, mask                    uint32
	window                        windows.Handle
	verb, file, params, directory *uint16
	show                          int32
	instance                      windows.Handle
	idList                        uintptr
	class                         *uint16
	classKey                      windows.Handle
	hotKey                        uint32
	icon, process                 windows.Handle
}

const differentUserExit = 43

func currentSID() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	return user.User.Sid.String(), nil
}

func readyName(id string) *uint16 {
	return windows.StringToUTF16Ptr(`Local\JingPan-ready-` + id)
}

func signalReady(id string) error {
	if len(id) < 26 || len(id) > 64 || strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
		return errors.New("无效的启动标识")
	}
	h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, readyName(id))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return windows.SetEvent(h)
}

func requestElevation() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	sid, err := currentSID()
	if err != nil {
		return err
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	id := rand.Text()
	ready, err := windows.CreateEvent(nil, 1, 0, readyName(id))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(ready)
	// Only this EXE and internally generated arguments are allowed. A new
	// instance always begins with a fresh scan, never a cleanup plan.
	const noCloseProcess = 0x40
	const noAsync = 0x100
	const noErrorUI = 0x400
	info := shellExecuteInfo{
		mask: noCloseProcess | noAsync | noErrorUI, verb: windows.StringToUTF16Ptr("runas"),
		file: windows.StringToUTF16Ptr(exe), directory: windows.StringToUTF16Ptr(system),
		params: windows.StringToUTF16Ptr(windows.ComposeCommandLine([]string{adminChild, sid, id})),
		show:   windows.SW_SHOWNORMAL,
	}
	info.size = uint32(unsafe.Sizeof(info))
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if e := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); e == nil || errors.Is(e, windows.Errno(1)) {
		defer windows.CoUninitialize()
	}
	launch := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	ok, _, err := launch.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return errCancelled
		}
		return err
	}
	if info.process == 0 {
		return errors.New("无法确认管理员进程")
	}
	defer windows.CloseHandle(info.process)
	event, err := windows.WaitForMultipleObjects([]windows.Handle{ready, info.process}, false, 30000)
	if err != nil {
		return err
	}
	if event == windows.WAIT_OBJECT_0 {
		return nil
	}
	var status uint32
	if event == windows.WAIT_OBJECT_0+1 && windows.GetExitCodeProcess(info.process, &status) == nil && status == differentUserExit {
		return errDifferentUser
	}
	return errors.New("管理员窗口未就绪")
}

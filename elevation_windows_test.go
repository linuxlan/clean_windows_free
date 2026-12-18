package main

import (
	"context"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

// Test the native readiness handshake without displaying an interactive UAC prompt on CI.
func TestWindowsElevationHandshake(t *testing.T) {
	if unsafe.Sizeof(shellExecuteInfo{}) != 112 {
		t.Fatal("wrong SHELLEXECUTEINFOW size")
	}
	if sid, err := currentSID(); err != nil || sid == "" {
		t.Fatal("cannot read current SID", err)
	}
	id := rand.Text()
	h, err := windows.CreateEvent(nil, 1, 0, readyName(id))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	if err := signalReady("../invalid"); err == nil {
		t.Fatal("invalid marker accepted")
	}
	if err := signalReady(id); err != nil {
		t.Fatal(err)
	}
	if event, err := windows.WaitForSingleObject(h, 100); err != nil || event != windows.WAIT_OBJECT_0 {
		t.Fatal("no readiness signal", err)
	}
	var s scanIssues
	s.issue("a", windows.ERROR_ACCESS_DENIED)
	s.issue("b", windows.ERROR_SHARING_VIOLATION)
	s.issue("c", windows.ERROR_LOCK_VIOLATION)
	if s.Denied != 1 || s.Locked != 2 {
		t.Fatal(s)
	}
}

// Opt-in check for the built x64 app on a disposable, already elevated CI runner.
// Never open a UAC prompt or interact with any cleanup controls during tests.
func TestWindowsAdminStartup(t *testing.T) {
	if os.Getenv("JINGPAN_TEST_BUILT_EXE") != "1" {
		t.Skip("requires a Windows build")
	}
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("runner has a standard token")
	}
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		t.Skip("runner has no WebView2 runtime")
	}
	sid, err := currentSID()
	if err != nil {
		t.Fatal(err)
	}
	id := rand.Text()
	h, err := windows.CreateEvent(nil, 1, 0, readyName(id))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join("dist", "JingPan-x64.exe"), adminChild, sid, id)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	event, err := windows.WaitForSingleObject(h, 30000)
	if err != nil || event != windows.WAIT_OBJECT_0 {
		t.Fatalf("built app did not reach its first scan: event=%d, err=%v", event, err)
	}
}

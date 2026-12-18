package main

import (
	"strings"
	"testing"
)

// Read-only integration check. Do not log program names or invoke uninstallers.
func TestWindowsCatalog(t *testing.T) {
	c := installed(t.Context())
	if len(c.Apps) == 0 {
		t.Fatal("no registered applications returned")
	}
	for _, app := range c.Apps {
		if app.Name == "" {
			t.Fatal("missing display name")
		}
		switch app.Method {
		case "protected", "settings":
			if app.target != "" {
				t.Fatal("non-executable entry has a target")
			}
		case "msi":
			if !productCode.MatchString(app.target) {
				t.Fatal("bad MSI identifier")
			}
		case "exe":
			if !strings.HasSuffix(strings.ToLower(app.target), ".exe") {
				t.Fatal("invalid executable")
			}
		default:
			t.Fatal("unsupported uninstall method")
		}
	}
	for _, cmd := range []string{`cmd.exe /C anything`, `"C:\Program Files\Example\Uninstall.exe" /S`, `..\unins000.exe`, `powershell.exe`, `\\server\path\uninstall.exe`} {
		if nativeUninstaller(cmd) != "" {
			t.Fatal("unsafe uninstall command accepted")
		}
	}
	if len(fixedDrives()) == 0 {
		t.Fatal("fixed drive list is empty")
	}
}

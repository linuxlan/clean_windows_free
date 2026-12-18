package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const uninstallKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`

func stringValue(k registry.Key, name string) string {
	s, t, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	if t == registry.EXPAND_SZ {
		s, _ = registry.ExpandString(s)
	}
	return strings.TrimSpace(s)
}
func numberValue(k registry.Key, name string) uint64 { v, _, _ := k.GetIntegerValue(name); return v }

var uninstallName = regexp.MustCompile(`(?i)^(unins[0-9]+|uninstall( [^\\/]+)?|uninst)\.exe$`)

// Only accept a standalone machine-wide uninstall executable in Program Files.
// Never execute an arbitrary command line, silent command, or script from a registry value.
func nativeUninstaller(cmd string) string {
	if cmd == "" || windows.GetCurrentProcessToken().IsElevated() {
		return ""
	}
	parts, e := windows.DecomposeCommandLine(cmd)
	if e != nil || len(parts) != 1 {
		return ""
	}
	path := filepath.Clean(parts[0])
	if !uninstallName.MatchString(filepath.Base(path)) || !filepath.IsAbs(path) {
		return ""
	}
	for _, id := range []*windows.KNOWNFOLDERID{windows.FOLDERID_ProgramFiles, windows.FOLDERID_ProgramFilesX86} {
		base, err := windows.KnownFolderPath(id, 0)
		if err != nil || base == "" || !contains(base, path) || filepath.Dir(path) == base {
			continue
		}
		if safeDirectory(filepath.Dir(path)) != nil {
			return ""
		}
		f, err := os.Lstat(path)
		if err == nil && f.Mode().IsRegular() && !linked(f) {
			return path
		}
	}
	return ""
}
func readDesktop(ctx context.Context) *catalog {
	elevated := windows.GetCurrentProcessToken().IsElevated()
	c := &catalog{}
	seen := map[string]bool{}
	for _, v := range []struct {
		h     registry.Key
		bits  uint32
		scope string
	}{
		{registry.LOCAL_MACHINE, registry.WOW64_64KEY, "系统"}, {registry.LOCAL_MACHINE, registry.WOW64_32KEY, "系统"},
		{registry.CURRENT_USER, registry.WOW64_64KEY, "用户"}, {registry.CURRENT_USER, registry.WOW64_32KEY, "用户"},
	} {
		k, err := registry.OpenKey(v.h, uninstallKey, registry.READ|v.bits)
		if err != nil {
			if !errors.Is(err, registry.ErrNotExist) {
				c.Warnings = append(c.Warnings, "部分注册表项不可读")
			}
			continue
		}
		names, err := k.ReadSubKeyNames(-1)
		k.Close()
		if err != nil {
			c.Warnings = append(c.Warnings, "软件列表读取不完整")
			continue
		}
		for _, name := range names {
			if ctx.Err() != nil {
				return c
			}
			key, err := registry.OpenKey(v.h, uninstallKey+`\`+name, registry.QUERY_VALUE|v.bits)
			if err != nil {
				continue
			}
			display := stringValue(key, "DisplayName")
			if display == "" || numberValue(key, "SystemComponent") == 1 || stringValue(key, "ParentKeyName") != "" {
				key.Close()
				continue
			}
			a := application{Name: display, Scope: v.scope, Version: stringValue(key, "DisplayVersion"), Publisher: stringValue(key, "Publisher"), Date: stringValue(key, "InstallDate"), identity: v.scope + ":" + name}
			if n := numberValue(key, "EstimatedSize"); n < 1<<44 {
				a.Estimate = int64(n) * 1024
			}
			path := filepath.Clean(strings.Trim(stringValue(key, "InstallLocation"), "\""))
			if filepath.IsAbs(path) && filepath.Dir(path) != path && localPath(path) {
				a.Path = path
			}
			if numberValue(key, "NoRemove") == 0 && !elevated {
				if numberValue(key, "WindowsInstaller") == 1 && productCode.MatchString(name) {
					a.Method = "msi"
					a.target = name
				} else if v.h == registry.LOCAL_MACHINE {
					if target := nativeUninstaller(stringValue(key, "UninstallString")); target != "" {
						a.Method = "exe"
						a.target = target
						if a.Path == "" {
							a.Path = filepath.Dir(target)
						}
					}
				}
			}
			key.Close()
			unique := a.identity + "\x00" + a.Version + "\x00" + a.Path
			if !seen[unique] {
				seen[unique] = true
				c.add(a)
			}
		}
	}
	return c
}

func installed(ctx context.Context) *catalog {
	c := readDesktop(ctx)
	sys, err := windows.GetSystemDirectory()
	if err == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		// Fixed, read-only query. No arguments originate from the UI or registry.
		cmd := exec.CommandContext(ctx, filepath.Join(sys, `WindowsPowerShell\v1.0\powershell.exe`), "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false); $apps=@(Get-AppxPackage -PackageTypeFilter Main | Where-Object { -not $_.NonRemovable } | Select-Object Name,InstallLocation,PublisherId,PackageFamilyName,@{n='Version';e={$_.Version.ToString()}}); ConvertTo-Json -InputObject $apps -Compress`)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if windows.GetCurrentProcessToken().IsElevated() {
			cmd.Dir = sys
			cmd.Env = append(cmd.Environ(), "PSModulePath="+filepath.Join(sys, `WindowsPowerShell\v1.0\Modules`))
		}
		var b []byte
		b, err = cmd.Output()
		if err == nil {
			var packages []struct{ Name, InstallLocation, PublisherId, PackageFamilyName, Version string }
			err = json.Unmarshal(b, &packages)
			if err == nil {
				for _, pkg := range packages {
					c.add(application{Name: pkg.Name, Version: pkg.Version, Scope: "应用包", Publisher: pkg.PublisherId, Path: pkg.InstallLocation, identity: pkg.PackageFamilyName})
				}
			}
		}
	}
	if err != nil {
		c.Warnings = append(c.Warnings, "未能读取当前用户的应用包，仍可查看桌面软件")
	}
	sort.SliceStable(c.Apps, func(i, j int) bool { return c.Apps[i].Estimate > c.Apps[j].Estimate })
	return c
}
func launch(action string, a application) error {
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	var program, args string
	switch action {
	case "cleanup":
		program = filepath.Join(sys, "cleanmgr.exe")
		args = "/d " + filepath.VolumeName(sys)
	case "storage":
		program = "ms-settings:storagesense"
	case "recycle":
		program = filepath.Join(filepath.Dir(sys), "explorer.exe")
		args = "shell:RecycleBinFolder"
	case "apps":
		program = "ms-settings:appsfeatures"
	case "uninstall":
		if protectApp(a) {
			return errors.New("已保护此软件的账号和数据")
		}
		switch a.Method {
		case "settings":
			program = "ms-settings:appsfeatures"
		case "msi", "exe":
			if err := readDesktop(context.Background()).verify(a); err != nil {
				return err
			}
			if a.Method == "msi" && productCode.MatchString(a.target) {
				program = filepath.Join(sys, "msiexec.exe")
				args = "/x " + a.target
			} else if a.Method == "exe" && a.target != "" {
				program = a.target
			} else {
				return errors.New("无法验证卸载程序")
			}
		default:
			return errors.New("无法卸载此程序")
		}
	default:
		return errors.New("无效的系统操作")
	}
	p, err := windows.UTF16PtrFromString(program)
	if err != nil {
		return err
	}
	params, _ := windows.UTF16PtrFromString(args)
	return windows.ShellExecute(0, nil, p, params, nil, windows.SW_SHOWNORMAL)
}

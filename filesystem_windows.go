package main

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func locations() layout {
	folder := func(id *windows.KNOWNFOLDERID) string { p, _ := windows.KnownFolderPath(id, 0); return p }
	return layout{folder(windows.FOLDERID_Profile), folder(windows.FOLDERID_LocalAppData), folder(windows.FOLDERID_RoamingAppData), folder(windows.FOLDERID_Windows), folder(windows.FOLDERID_ProgramData), folder(windows.FOLDERID_ProgramFiles)}
}
func localPath(path string) bool {
	drive := filepath.VolumeName(path)
	if len(drive) != 2 || drive[1] != ':' || strings.Contains(path[2:], ":") {
		return false
	}
	p, e := windows.UTF16PtrFromString(drive + "\\")
	return e == nil && windows.GetDriveType(p) == windows.DRIVE_FIXED
}
func linked(i os.FileInfo) bool {
	return i.Sys().(*syscall.Win32FileAttributeData).FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
func creation(i os.FileInfo) int64 {
	return i.Sys().(*syscall.Win32FileAttributeData).CreationTime.Nanoseconds()
}
func volumes(paths []string) []disk {
	paths = append(paths, locations().system)
	var disks []disk
	seen := map[string]bool{}
	for _, p := range paths {
		name := strings.ToUpper(filepath.VolumeName(p))
		if seen[name] || name == "" {
			continue
		}
		seen[name] = true
		d := disk{Name: name}
		root, _ := windows.UTF16PtrFromString(name + "\\")
		if windows.GetDiskFreeSpaceEx(root, &d.Free, &d.Total, nil) == nil {
			disks = append(disks, d)
		}
	}
	sort.Slice(disks, func(a, b int) bool { return disks[a].Name < disks[b].Name })
	return disks
}

// Open exclusively and delete through the very same handle. Verify the final
// path too, in case an ancestor was replaced with a junction since scanning.
func removeChecked(f candidate) error {
	expected := `\\?\` + f.path
	p, err := windows.UTF16PtrFromString(expected)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(p, windows.DELETE|windows.FILE_READ_ATTRIBUTES, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	var info windows.ByHandleFileInformation
	if err = windows.GetFileInformationByHandle(h, &info); err != nil {
		return err
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_READONLY) != 0 || info.NumberOfLinks != 1 ||
		info.CreationTime.Nanoseconds() != f.created || info.LastWriteTime.Nanoseconds() != f.modified ||
		int64(info.FileSizeHigh)<<32+int64(info.FileSizeLow) != f.size {
		return errors.New("文件属性或内容已变更，或存在硬链接")
	}
	buf := make([]uint16, len(expected)+2)
	n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), 0)
	if err != nil {
		return err
	}
	if int(n) >= len(buf) || !strings.EqualFold(expected, windows.UTF16ToString(buf[:n])) {
		return errors.New("文件路径已变化")
	}
	remove := byte(1)
	return windows.SetFileInformationByHandle(h, windows.FileDispositionInfo, &remove, 1)
}

func running() map[string]string {
	busy := map[string]string{}
	failed := func() map[string]string {
		for _, c := range categories {
			if guarded(c.ID) {
				busy[c.ID] = "无法检查进程，请重新扫描"
			}
		}
		return busy
	}
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return failed()
	}
	defer windows.CloseHandle(h)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(h, &entry); err == nil; err = windows.Process32Next(h, &entry) {
		name := strings.ToLower(windows.UTF16ToString(entry.ExeFile[:]))
		if kind := clientProcess(name); kind != "" {
			busy[kind] = "正在运行，请先从任务栏右下角退出"
		}
		switch {
		case strings.Contains(name, "adspower"), name == "sunbrowser.exe", name == "flowerbrowser.exe":
			busy["ads"] = "请退出 AdsPower 后重新扫描"
		case strings.Contains(name, "bitbrowser"), strings.Contains(name, "比特浏览器"), strings.Contains(name, "比特指纹浏览器"), name == "bitbrowserkernel.exe":
			busy["bit"] = "请退出比特浏览器后重新扫描"
		case name == "msedge.exe":
			busy["edge"] = "请退出 Edge 后重新扫描"
		case name == "chrome.exe":
			busy["chrome"] = "请退出 Chrome 后重新扫描"
			// Some fingerprint browser kernels are also named chrome.exe.
			proc, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, entry.ProcessID)
			if e == nil {
				path := make([]uint16, 1024)
				size := uint32(len(path))
				if windows.QueryFullProcessImageName(proc, 0, &path[0], &size) == nil {
					s := strings.ToLower(windows.UTF16ToString(path[:size]))
					if strings.Contains(s, "bitbrowser") || strings.Contains(s, "比特浏览器") {
						busy["bit"] = "请关闭比特环境后重新扫描"
					}
					if strings.Contains(s, "adspower") {
						busy["ads"] = "请关闭 AdsPower 环境后重新扫描"
					}
				}
				windows.CloseHandle(proc)
			}
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return failed()
	}
	return busy
}

func fixedDrives() []string {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var paths []string
	for ch := 'A'; ch <= 'Z'; ch++ {
		root := string(ch) + ":\\"
		if mask&(1<<(ch-'A')) != 0 && localPath(root) {
			paths = append(paths, root)
		}
	}
	return paths
}

func sharingViolation(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}

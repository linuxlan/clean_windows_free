package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInventoryFindsMovedProfiles(t *testing.T) {
	base := fixture(t)
	paths := []string{"Tools/AdsPower Cache/abc/Default/Cache/Cache_Data/index", "Profiles/比特指纹浏览器/env/Default/Code Cache/js/1234567890abcdef_0"}
	for _, p := range paths {
		put(t, base, p, 123)
	}
	for _, p := range []string{"Tools/AdsPower Cache/abc/Default/Network/Cookies", "Tools/AdsPower Cache/backup/old/Default/GPUCache/index", "Tools/AdsPower Cache/chrome_128/Default/GPUCache/index", "Profiles/比特指纹浏览器/env/Default/Local Storage/GPUCache/index", "Profiles/比特指纹浏览器/env/Default/Service Worker/CacheStorage/index", "Movable/Local State", "Movable/Default/Preferences", "Backup/BitBrowser/b/Default/GPUCache/index", "Windows.old/AdsPower/old/Default/GPUCache/index", "myadspowerfiles/Default/GPUCache/index", "BitBrowserData/paper.pdf"} {
		put(t, base, p, 43)
	}
	a := inventory(t.Context(), []string{base}, layout{}, quiet)
	d := mergeDiscovered(layout{}, nil, nil, []string{base}, a)
	if len(d) != 2 || len(a.Unknown) != 2 || a.Files != 13 || a.Roots[0].Total != 2*123+11*43 {
		t.Fatalf("found=%v pending=%v files=%d", d, a.Unknown, a.Files)
	}
	// An ambiguous brand name may be suggested but never automatically selected.
	for _, s := range d {
		if strings.Contains(s.Path, "myadspowerfiles") {
			t.Fatal("unverified directory attributed automatically")
		}
	}
	r := scan(t.Context(), d, time.Now(), quiet)
	if r.Groups[0].Bytes != 123 || r.Groups[1].Bytes != 123 || r.Groups[0].Backups != 43 || r.Groups[0].Kernels != 43 {
		t.Fatalf("unexpected groups %+v %+v", r.Groups[0], r.Groups[1])
	}
	// No information-only paths can be sent for deletion.
	if _, err := plan(r, []int{0}); err == nil {
		t.Fatal("invalid selection")
	}
	for _, p := range paths {
		expect(t, filepath.Join(base, p), true)
	}
	if _, e := chooseDrives([]string{base}, filepath.Dir(base)); e == nil {
		t.Fatal("unlisted root accepted")
	}
	if _, e := addSource(layout{}, nil, source{"ads", filepath.Join(base, "Backup", "BitBrowser")}); e == nil {
		t.Fatal("backup selected")
	}
}
func TestInventoryTreeAndCancel(t *testing.T) {
	root := fixture(t)
	for i := range 86 {
		put(t, root, fmt.Sprintf("sub%d/file", i), i+1)
	}
	put(t, root, "Downloads/file", 110)
	put(t, root, "pagefile.sys", 2)
	for _, name := range []string{"Local", "Roaming", "LocalLow"} {
		put(t, root, "AppData/"+name+"/sample", 10)
	}
	if err := os.Symlink(root, filepath.Join(root, "link")); err == nil {
		t.Log("testing loop")
	}
	a := inventory(t.Context(), []string{root}, layout{}, quiet)
	p, err := a.page(0, 0)
	if err != nil || p.Current.Files != 91 || p.Current.Total != 3883 || p.Current.Direct != 2 || len(p.Rows) != 80 || p.Rows[0].Total != 110 || len(a.Highlights) != 2 {
		t.Fatalf("unexpected inventory %+v, %v", p, err)
	}
	second, err := a.page(0, 80)
	if err != nil || len(second.Rows) != 8 {
		t.Fatal("paging failed")
	}
	if _, err := a.page(0, -1); err == nil {
		t.Fatal("negative offset")
	}
	if _, err := a.page(10000, 0); err == nil {
		t.Fatal("invalid folder accepted")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if inventory(ctx, []string{root}, layout{}, quiet).Files != 0 {
		t.Fatal("did not stop")
	}
}
func TestWindowsCleanupBoundaries(t *testing.T) {
	root := fixture(t)
	l := layout{system: filepath.Join(root, "Windows"), local: filepath.Join(root, "AppData", "Local"), programData: filepath.Join(root, "ProgramData")}
	old := time.Now().Add(-40 * 24 * time.Hour)
	mark := func(path string) string {
		p := put(t, root, path, 28)
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
		return p
	}
	hashes := strings.Repeat("a", 56)
	remove := []string{"Windows/MEMORY.DMP", "Windows/Minidump/old.dmp", "Windows/Logs/CBS/CbsPersist_123.cab", "Windows/Logs/DISM/dism.log.bak", "ProgramData/Microsoft/Windows/WER/ReportArchive/a/Report.wer", "AppData/Local/Microsoft/Windows/Explorer/thumbcache_96.db", "AppData/Local/AMD/DxCache/old.dxcache", "AppData/Local/pip/Cache/http-v2/a/" + hashes + ".body"}
	keep := []string{"Windows/System32/driver.sys", "Windows/Logs/CBS/CBS.log", "Windows/Logs/DISM/dism.log", "Windows/WinSxS/file.cab", "Windows/SoftwareDistribution/Download/update.cab", "ProgramData/Microsoft/Windows/WER/ReportQueue/a/Report.wer", "AppData/Local/Microsoft/Windows/Explorer/iconcache_96.db", "AppData/Local/AMD/DxCache/account.db", "AppData/Local/pip/Cache/http-v2/config.json", "AppData/Local/Temp/Local Storage/000005.log"}
	for _, p := range append(remove, keep...) {
		mark(p)
	}
	fresh := put(t, root, "Windows/Minidump/new.dmp", 22)
	r := scan(t.Context(), sources(l, nil), time.Now(), quiet)
	out := clean(t.Context(), r.Items, quiet)
	if out.Files != len(remove) {
		t.Fatalf("%+v", out)
	}
	for _, p := range remove {
		expect(t, filepath.Join(root, p), false)
	}
	for _, p := range keep {
		expect(t, filepath.Join(root, p), true)
	}
	expect(t, fresh, true)
}
func TestApplicationGuard(t *testing.T) {
	var c catalog
	for _, name := range []string{"AdsPower Global", "比特指纹浏览器", "BitBrowser Global", "SunBrowser", "Sample"} {
		c.add(application{Name: name, Method: "msi", identity: name})
	}
	launched := 0
	s := session{state: state{Catalog: &c}, launch: func(action string, a application) error { launched++; return nil }}
	for i := range 4 {
		if _, err := s.call(request{Op: "uninstall", Index: i, Confirm: true}); err == nil {
			t.Fatal("protected uninstall allowed")
		}
	}
	if _, err := s.call(request{Op: "uninstall", Index: 4}); err == nil {
		t.Fatal("no confirmation")
	}
	if _, err := s.call(request{Op: "uninstall", Index: 7, Confirm: true}); err == nil {
		t.Fatal("invalid app")
	}
	if _, err := s.call(request{Op: "system", Kind: "custom"}); err == nil {
		t.Fatal("arbitrary launch")
	}
	if _, err := s.call(request{Op: "uninstall", Index: 4, Confirm: true}); err != nil || launched != 1 {
		t.Fatal(err, launched)
	}
	old, _ := c.get(4)
	if c.verify(old) != nil {
		t.Fatal("valid identity rejected")
	}
	old.target = "replaced"
	if c.verify(old) == nil {
		t.Fatal("changed target accepted")
	}
}

func TestSystemAccessReporting(t *testing.T) {
	root := fixture(t)
	l := layout{programData: filepath.Join(root, "ProgramData"), programFiles: filepath.Join(root, "Program Files")}
	a := &analysis{}
	for _, rel := range []string{
		"Program Files/Windows Defender Advanced Threat Protection/Classification/Configuration",
		"ProgramData/Microsoft/Windows/SystemData",
		"ProgramData/Microsoft/Windows Defender Advanced Threat Protection/Cache",
		"ProgramData/Microsoft/Windows Defender Advanced Threat Protection/Cyber",
		"ProgramData/Microsoft/Windows Defender Advanced Threat Protection/DataCollection",
		"ProgramData/Microsoft/Windows Defender Advanced Threat Protection/Downloads",
		"ProgramData/Microsoft/Windows Defender Advanced Threat Protection/SenseCM",
		"ProgramData/Microsoft/Windows Defender Advanced Threat Protection/SenseNDR",
	} {
		path := filepath.Join(root, rel)
		a.readIssue(l, path, &os.PathError{Path: path, Op: "open", Err: os.ErrPermission})
	}
	for _, rel := range []string{
		"ProgramData/Microsoft/Windows/SystemData-old", "Documents/Windows Defender", "Program Files/Windows Defender Notes", "Windows/Temp", "Users/Admin/AppData", "backup/ProgramData/Microsoft/Windows/SystemData", "Docs/System Volume Information", "AppData/Local/Temp", "Client/Cache",
	} {
		a.readIssue(l, filepath.Join(root, rel), os.ErrPermission)
	}
	if a.SystemDenied != 8 || len(a.SystemPaths) != 8 || a.Denied != 9 || len(a.Warnings) != 9 {
		t.Fatalf("%+v", a)
	}
	a.readIssue(l, a.SystemPaths[0], os.ErrNotExist)
	if a.Missing != 1 || a.SystemDenied != 8 {
		t.Fatal("misclassified non-permission error")
	}
	for range 80 {
		a.readIssue(l, a.SystemPaths[0], os.ErrPermission)
	}
	if a.SystemDenied != 88 || len(a.SystemPaths) != maxIssueExamples {
		t.Fatal("sample cap affected totals")
	}
}

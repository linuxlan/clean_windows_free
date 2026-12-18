package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
func put(t *testing.T, root, path string, n int) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(strings.Repeat("x", n)), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func quiet(string, int) {}
func expect(t *testing.T, p string, exists bool) {
	t.Helper()
	_, err := os.Stat(p)
	if (exists && err != nil) || (!exists && !os.IsNotExist(err)) {
		t.Fatalf("expected %s exists=%t, got %v", p, exists, err)
	}
}
func TestFingerprintScanAndSelect(t *testing.T) {
	base := fixture(t)
	a := filepath.Join(base, "adspower_global")
	b := filepath.Join(base, "BitBrowser")
	put(t, a, "Preferences", 11)
	put(t, a, "Cache/ID001/Local State", 17)
	cache := put(t, a, "Cache/ID001/Default/Cache/Cache_Data/a102030405060708_0", 75)
	put(t, a, "Cache/ID001/Default/Code Cache/js/index-dir/the-real-index", 3)
	keep := []string{}
	for _, p := range []string{"Cookies", "Network/Cookies", "Preferences", "Login Data", "Extensions/addon/index", "Local Storage/store", "IndexedDB/db", "Service Worker/CacheStorage/index", "Cache/Cache_Data/report.pdf", "Cache/index.txt", "History", "Bookmarks"} {
		keep = append(keep, put(t, a, "Cache/ID001/Default/"+p, 6))
	}
	keep = append(keep, put(t, a, "backups/bk/Default/Cache/Cache_Data/index", 20))
	keep = append(keep, put(t, b, "b2/Default/GPUCache/data_3", 21))
	put(t, b, "b2/Default/IndexedDB/records", 310)
	roots := sources(layout{roaming: base}, nil)
	r := scan(t.Context(), roots, time.Now(), quiet)
	if r.Groups[0].Total != 198 || r.Groups[0].Bytes != 78 || r.Groups[1].Bytes != 21 || r.Groups[1].Total != 331 {
		t.Fatalf("%+v %+v", r.Groups[0], r.Groups[1])
	}
	if len(r.Items) != 4 || r.Items[0].Kind != "bit" || r.Items[1].Total != 167 || !r.Items[1].Profile {
		t.Fatalf("%+v", r.Items)
	}
	i := r.Items[1]
	if _, err := plan(r, []int{400}); err == nil {
		t.Fatal("invalid ID accepted")
	}
	r.Groups[0].Blocked = "busy"
	if _, err := plan(r, []int{i.ID}); err == nil {
		t.Fatal("busy browser accepted")
	}
	r.Groups[0].Blocked = ""
	selected, err := plan(r, []int{i.ID, i.ID})
	if err != nil || len(selected) != 1 {
		t.Fatal(err)
	}
	out := clean(t.Context(), selected, quiet)
	if out.Bytes != 78 || out.Files != 2 || out.Skipped > 0 {
		t.Fatalf("%+v", out)
	}
	expect(t, cache, false)
	for _, p := range keep {
		expect(t, p, true)
	}
	r = scan(t.Context(), roots, time.Now(), quiet)
	if r.Groups[0].Bytes != 0 || r.Groups[1].Bytes != 21 {
		t.Fatal("wrong scope")
	}
}
func TestOldFilesAndChanges(t *testing.T) {
	base := fixture(t)
	old := time.Now().Add(-8 * 24 * time.Hour)
	names := []string{"fresh.tmp", "clean.log", "changed.tmp", "gone.tmp", "document.pdf", "other.log"}
	var files []string
	for i, n := range names {
		p := put(t, base, n, 12)
		files = append(files, p)
		if i > 0 {
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.Link(files[5], filepath.Join(base, "hardlink")); err != nil {
		t.Fatal(err)
	}
	r := scan(t.Context(), []source{{"temp", base}, {"temp", base}}, time.Now(), quiet)
	if r.Groups[2].Files != 4 {
		t.Fatal(r.Groups[2])
	}
	put(t, base, names[2], 13)
	os.Remove(files[3])
	newFile := put(t, base, "new.tmp", 4)
	c := clean(t.Context(), r.Items, quiet)
	if c.Files != 1 || c.Skipped != 3 || c.Bytes != 12 {
		t.Fatalf("%+v", c)
	}
	expect(t, files[1], false)
	for _, i := range []int{0, 2, 4, 5} {
		expect(t, files[i], true)
	}
	expect(t, newFile, true)
}
func TestCustomAndLinks(t *testing.T) {
	base := fixture(t)
	dir := filepath.Join(base, "自定义")
	put(t, dir, "x/Default/Code Cache/wasm/0123456789abcdef_1", 26)
	other := filepath.Join(base, "outside")
	outside := put(t, other, "Default/GPUCache/index", 33)
	l := layout{home: filepath.Join(base, "user")}
	extra, e := addSource(l, nil, source{"ads", dir})
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []source{{"temp", other}, {"bit", dir}, {"ads", filepath.Join(dir, "x")}, {"ads", base}, {"ads", "relative"}} {
		if _, e := addSource(l, extra, s); e == nil {
			t.Fatalf("accepted %+v", s)
		}
	}
	alias := filepath.Join(dir, "alias")
	if e := os.Symlink(other, alias); e == nil {
		if safeDirectory(filepath.Join(alias, "Default")) == nil {
			t.Fatal("linked ancestor accepted")
		}
	}
	r := scan(t.Context(), extra, time.Now(), quiet)
	if r.Groups[0].Bytes != 26 {
		t.Fatal(r.Groups[0])
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if !clean(ctx, r.Items, quiet).Stopped {
		t.Fatal("not stopped")
	}
	expect(t, outside, true)
}
func TestSessionVersionAndConfirmation(t *testing.T) {
	root := fixture(t)
	p := put(t, root, "D3DSCache/a.bin", 124)
	s := &session{layout: layout{local: root}}
	wait := func() state {
		for range 500 {
			st, _ := s.call(request{Op: "status"})
			if st.Phase == "ready" {
				return st
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("timeout")
		return state{}
	}
	if _, err := s.call(request{Op: "scan"}); err != nil {
		t.Fatal(err)
	}
	st := wait()
	q := request{Op: "clean", Version: st.Version, IDs: []int{st.Report.Items[0].ID}}
	if _, err := s.call(q); err == nil {
		t.Fatal("missing confirmation")
	}
	expect(t, p, true)
	q.Confirm = true
	if _, err := s.call(q); err != nil {
		t.Fatal(err)
	}
	final := wait()
	if final.Result.Bytes != 124 || final.Report.Groups[4].Bytes != 0 {
		t.Fatalf("%+v", final)
	}
	if _, err := s.call(q); err == nil {
		t.Fatal("stale request accepted")
	}
	expect(t, p, false)
}

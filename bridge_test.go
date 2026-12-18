//go:build !windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Local fixture bridge for the browser smoke test. No real user paths accepted.
func TestUIBridge(t *testing.T) {
	if os.Getenv("JINGPAN_UI_TEST") != "1" {
		t.Skip("interactive smoke test")
	}
	base := fixture(t)
	root := filepath.Join(base, "AppData")
	add := func(p string, mb int64) {
		path := put(t, root, p, 0)
		if e := os.Truncate(path, mb<<20); e != nil {
			t.Fatal(e)
		}
		old := time.Now().Add(-10 * 24 * time.Hour)
		os.Chtimes(path, old, old)
	}
	for i, n := range []string{"adspower_global/Cache/01fd132a", "BitBrowser/cache/e084cf77", "adspower_global/Cache/1089a19b", "BitBrowser/cache/8a44c727"} {
		add(n+"/Default/Cache/Cache_Data/index", int64(i+1)*375)
		add(n+"/Default/IndexedDB/keep", int64(4-i)*820)
	}
	for i, p := range []string{"Temp/file.tmp", "CrashDumps/test.dmp", "D3DSCache/a.bin", "Google/Chrome/User Data/Default/GPUCache/data_0", "Microsoft/Edge/User Data/Default/Code Cache/js/index"} {
		add(p, int64(i+1)*167)
	}
	custom := filepath.Join(base, "other")
	put(t, custom, "UserA/Default/GPUCache/index", 44)
	s := session{layout: layout{local: root}, open: func(string) error { return nil }}
	in := json.NewDecoder(os.Stdin)
	for {
		var q request
		if in.Decode(&q) != nil {
			return
		}
		if q.Op == "add" {
			q.Path = custom
		}
		st, e := s.call(q)
		if e != nil {
			t.Fatal(e)
		}
		if st.Report != nil {
			clone := *st.Report
			clone.Disks = []disk{{"C:", 79 << 30, 256 << 30}}
			st.Report = &clone
		}
		b, _ := json.Marshal(st)
		fmt.Println(strings.ReplaceAll(string(b), base, "C:/Users/Demo"))
	}
}

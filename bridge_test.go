//go:build !windows

package main

import (
	"context"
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
	appData := filepath.Join(base, "AppData")
	root := filepath.Join(appData, "Local")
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
	add("../Roaming/Telegram Desktop/tdata/user_data/media_cache/0/FA/123456ABCDEF", 2260)
	add("../Roaming/Telegram Desktop/tdata/key_datas", 2)
	add("../Roaming/Tencent/WeChat/XWeb/Default/Cache/Cache_Data/data_1", 843)
	add("../Roaming/Tencent/WeChat/Msg/chat.db", 2156)
	add("Tencent/QQ/Code Cache/js/1234567890abcdef_0", 821)
	add("Tencent/QQ/nt_data/msg.db", 465)
	add("../LocalLow/Sample/GameData/texture", 490)
	add("../../Windows/Minidump/system.dmp", 633)
	add("../../Windows/Logs/CBS/CbsPersist_20260517.cab", 352)
	add("../../Downloads/demo-project/video.mp4", 4600)
	add("../../Apps/AdsPower Cache/06331a/Default/GPUCache/index", 1200)
	add("../../Apps/Other/Default/Preferences", 11)
	add("../../Apps/Other/Local State", 1)
	add("Microsoft/Windows/Explorer/thumbcache_96.db", 132)
	add("NVIDIA/DXCache/test.bin", 347)
	add("Microsoft/Windows/WER/ReportArchive/a/Report.wer", 2)
	add("../../Program Files/Studio/Library/main.dat", 980)
	qqActive := true
	showDenied := true
	var apps catalog
	for _, name := range []string{"微信", "QQ", "Telegram Desktop"} {
		apps.add(application{Name: name, Scope: "用户", Method: "exe"})
	}
	apps.add(application{Name: "Studio", Publisher: "Example Inc.", Version: "5.2.1", Path: filepath.Join(base, "Program Files", "Studio"), Estimate: 1024 << 20, Scope: "系统", Method: "exe"})
	apps.add(application{Name: "AdsPower Global", Scope: "用户", Path: filepath.Join(root, "adspower_global"), Estimate: 410 << 20})
	apps.add(application{Name: "Example Notes", Scope: "应用包", Version: "2.1"})
	s := session{state: state{Drives: []string{base}, AppData: appData}, layout: layout{local: root, roaming: filepath.Join(appData, "Roaming"), system: filepath.Join(base, "Windows")},
		elevate: func() error { return errCancelled }, quit: func() {},
		installed: func(context.Context) *catalog { return &apps },
		open:      func(string) error { return nil }, launch: func(string, application) error { return nil }}
	in := json.NewDecoder(os.Stdin)
	for {
		var q request
		if in.Decode(&q) != nil {
			return
		}
		if q.Op == "analyze" && q.Path != "" {
			q.Path = base
		}
		if q.Op == "add" {
			q.Path = custom
		}
		if q.Op == "availability" {
			qqActive = false
		}
		if q.Op == "scan" && q.Version > 0 {
			showDenied = false
		}
		st, e := s.call(q)
		if e != nil {
			t.Fatal(e)
		}
		if st.Report != nil {
			clone := *st.Report
			if showDenied {
				for i := range 372 {
					clone.issue(fmt.Sprintf("C:/Windows/Temp/Protected-%d", i), os.ErrPermission)
				}
			} else {
				st.Admin = true
				st.AccessNote = ""
			}
			if qqActive {
				clone.Groups = append([]*group(nil), clone.Groups...)
				for j, g := range clone.Groups {
					if g.ID == "qq" {
						copyQQ := *g
						copyQQ.Blocked = "QQ 正在运行"
						clone.Groups[j] = &copyQQ
					}
				}
			}
			if st.Analysis != nil && len(st.Analysis.Roots) > 0 && st.Analysis.Roots[0].Path == base {
				a := *st.Analysis
				l := layout{programData: "C:/ProgramData", programFiles: "C:/Program Files"}
				a.readIssue(l, "C:/Program Files/Windows Defender Advanced Threat Protection/Classification/Configuration", os.ErrPermission)
				a.readIssue(l, "C:/ProgramData/Microsoft/Windows/SystemData", os.ErrPermission)
				for _, part := range []string{"Cache", "Cyber", "DataCollection", "Downloads", "SenseCM", "SenseNDR"} {
					a.readIssue(l, "C:/ProgramData/Microsoft/Windows Defender Advanced Threat Protection/"+part, os.ErrPermission)
				}
				for i := range 9 {
					a.readIssue(l, fmt.Sprintf("C:/Example/Restricted-%d", i), os.ErrPermission)
				}
				if st.Page != nil && st.Page.Current.Path == base {
					page := *st.Page
					page.Rows = append([]folder{{Path: "C:/ProgramData/Microsoft/Windows/SystemData", Unreadable: true}}, page.Rows...)
					page.Count++
					st.Page = &page
				}
				st.Analysis = &a
			}
			clone.Disks = []disk{{"C:", 79 << 30, 256 << 30}}
			st.Report = &clone
		}
		b, _ := json.Marshal(st)
		fmt.Println(strings.ReplaceAll(string(b), base, "C:/Users/Demo"))
	}
}

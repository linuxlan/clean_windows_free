package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAppDataCacheBoundaries(t *testing.T) {
	root := fixture(t)
	l := layout{local: filepath.Join(root, "Local"), roaming: filepath.Join(root, "Roaming")}
	remove := []string{
		"Roaming/Tencent/WeChat/XWeb/Default/Cache/Cache_Data/12345678abcdefab_0",
		"Local/Tencent/Weixin/WMPF/User Data/Default/Code Cache/js/index-dir/the-real-index",
		"Roaming/Tencent/QQNT/GPUCache/data_0",
		"Local/Tencent/QQ/Cache/Cache_Data/f_12abcd",
		"Roaming/Telegram Desktop/tdata/user_data/media_cache/0/A1/ABCDEF012345",
		"Roaming/Telegram Desktop/tdata/user_data#2/cache/12/ff/abcDEF678900",
		"Roaming/discord/Cache/Cache_Data/index",
		"Roaming/Slack/Code Cache/js/0123456789abcdff_1",
		"Roaming/Code/GPUCache/data_2",
	}
	keep := []string{
		"Roaming/Tencent/WeChat/Msg/Cache/Cache_Data/data_0",
		"Roaming/Tencent/WeChat/XWeb/Default/Network/Cookies",
		"Roaming/Tencent/WeChat/XWeb/Default/Cache/Cache_Data/voice.amr",
		"Local/Tencent/Weixin/WMPF/IndexedDB/Default/GPUCache/index",
		"Local/Tencent/Weixin/db_storage/message_0.db",
		"Local/Tencent/Weixin/FileStorage/Cache/Cache_Data/index",
		"Local/Tencent/QQ/nt_data/GPUCache/index",
		"Local/Tencent/QQ/Cache/history.db",
		"Local/Tencent/QQ/unknown/Default/GPUCache/index",
		"Roaming/Tencent/QQNT/Local Storage/leveldb/000003.log",
		"Roaming/Tencent/QQNT/Downloads/Cache/Cache_Data/data_0",
		"Roaming/Telegram Desktop/tdata/key_datas",
		"Roaming/Telegram Desktop/tdata/settingss",
		"Roaming/Telegram Desktop/tdata/user_data/media_cache/0/binlog",
		"Roaming/Telegram Desktop/tdata/user_data/cache/0/12/binlog-ready",
		"Roaming/Telegram Desktop/tdata/user_data/cache/0/12/12345678901g",
		"Roaming/Telegram Desktop/tdata/user_data/cache/0/12/12345678901",
		"Roaming/Telegram Desktop/tdata/user_data#x/cache/0/12/123456789012",
		"Roaming/Telegram Desktop/tdata/user_data/downloads/0/12/123456789012",
		"Roaming/Telegram Desktop/tdata/user_data/cache/0/12/123456789012.jpg",
		"Roaming/Telegram Desktop/tdata/GPUCache/data_0",
		"Roaming/Code/User/History/GPUCache/data_0",
		"Roaming/Slack/Service Worker/CacheStorage/index",
		"Roaming/discord/Local Storage/leveldb/LOG",
	}
	for _, p := range append(remove, keep...) {
		put(t, root, p, 12)
	}
	r := scan(t.Context(), sources(l, nil), time.Now(), quiet)
	var ids []int
	for _, i := range r.Items {
		if i.Profile {
			t.Fatalf("chat data counted as a profile: %v", i)
		}
		if i.Files > 0 {
			ids = append(ids, i.ID)
		}
	}
	for _, g := range r.Groups {
		if g.ID == "qq" {
			g.Blocked = "running"
			if _, err := plan(r, ids); err == nil {
				t.Fatal("running QQ accepted")
			}
			g.Blocked = ""
		}
	}
	selected, err := plan(r, ids)
	if err != nil {
		t.Fatal(err)
	}
	out := clean(t.Context(), selected, quiet)
	if out.Files != len(remove) || out.Skipped != 0 {
		t.Fatalf("unexpected result %+v", out)
	}
	for _, p := range remove {
		expect(t, filepath.Join(root, p), false)
	}
	for _, p := range keep {
		expect(t, filepath.Join(root, p), true)
	}
}

func TestAutomaticDiscovery(t *testing.T) {
	root := fixture(t)
	l := layout{home: filepath.Join(root, "Users", "ThisUser")}
	for _, path := range []string{
		"Custom/AdsPower Global Cache/a/Default/GPUCache/index",
		"Custom/比特浏览器环境/b/Default/Code Cache/js/index",
		"Downloads/AdsPower/d/Default/GPUCache/index",
		"Users/Other/BitBrowser/Default/GPUCache/index",
		"backup/AdsPower/e/Default/GPUCache/index",
		"Custom/unbranded/u/Default/GPUCache/index",
		"Custom/AdsPower Data/no-evidence.txt",
	} {
		put(t, root, path, 8)
	}
	s := session{layout: l, state: state{Drives: []string{root}}}
	st, err := s.call(request{Op: "scan"})
	end := time.Now().Add(10 * time.Second)
	for err == nil && (st.Phase != "ready" || st.Searching) && time.Now().Before(end) {
		time.Sleep(time.Millisecond)
		if st.Phase == "ready" && st.Searching {
			res, e := s.call(request{Op: "discovery", Version: st.Version})
			if e != nil {
				t.Fatal(e)
			}
			if res.Searching {
				continue
			}
			st = res
		} else {
			st, err = s.call(request{Op: "status"})
		}
	}
	if err != nil || st.Phase != "ready" || len(st.Discovered) != 2 || st.Report.Groups[0].Bytes != 8 || st.Report.Groups[1].Bytes != 8 {
		t.Fatalf("discovery: %v %v %v", st.Phase, st.Discovered, err)
	}
	if _, err := s.call(request{Op: "clean", Version: 1, Confirm: true, IDs: []int{1}}); err == nil {
		t.Fatal("accepted stale selection")
	}
}

func TestClientIdentity(t *testing.T) {
	for exe, kind := range map[string]string{"WeChatAppEx.exe": "wechat", "WEIXIN.EXE": "wechat", "QQ.exe": "qq", "qqnt.exe": "qq", "Telegram.exe": "telegram", "NotTelegram.exe": ""} {
		if clientProcess(exe) != kind {
			t.Error(exe)
		}
	}
	var c catalog
	for title, want := range map[string]string{"微信": "wechat", "WeChat": "wechat", "腾讯QQ": "qq", "QQNT": "qq", "QQ音乐": "", "Telegram Desktop": "telegram", "TelegramMessengerLLP.TelegramDesktop": "telegram", "Bit Browser": "bit", "AdsPower Global": "ads"} {
		c.add(application{Name: title, Method: "exe", target: "uninstall.exe"})
		entry := c.Apps[len(c.Apps)-1]
		if entry.Kind != want || (want != "" && (entry.Method != "protected" || entry.target != "" || c.verify(entry) == nil)) {
			t.Errorf("%s: %+v", title, entry)
		}
	}
}

package main

import "strings"

func guarded(kind string) bool {
	switch kind {
	case "wechat", "qq", "telegram", "discord", "slack", "vscode":
		return true
	}
	return browser(kind)
}

func clientProcess(name string) string {
	switch strings.ToLower(name) {
	case "wechat.exe", "weixin.exe", "wechatappex.exe", "weixinappex.exe", "wechatbrowser.exe", "wechatapp.exe", "weixinbrowser.exe", "weixinappex64.exe":
		return "wechat"
	case "qq.exe", "qqnt.exe", "qqexternal.exe", "qqapp.exe", "qqprotect.exe", "qqbrowser.exe":
		return "qq"
	case "telegram.exe", "telegramdesktop.exe":
		return "telegram"
	case "discord.exe":
		return "discord"
	case "slack.exe":
		return "slack"
	case "code.exe":
		return "vscode"
	}
	return ""
}

// Do not pick up old log or temp files from a portable client under Temp.
func appDataName(name string) bool {
	switch strings.ToLower(name) {
	case "tdata", "telegram desktop", "wechat", "weixin", "xwechat", "wechat files", "xwechat_files", "tencent files", "tencent", "qq", "qqnt", "user data", "default", "discord", "slack", "code":
		return true
	}
	return brand(name) != ""
}

// Only recognize the exact version/shard/payload layout of Telegram Desktop.
// Keep binlog, account files, settings, downloads and unrecognized formats.
func telegramPayload(dir, name string) bool {
	if len(name) != 12 || !isHex(name) {
		return false
	}
	p := strings.Split(dir, "/")
	if len(p) != 5 || p[0] != "tdata" || (p[2] != "cache" && p[2] != "media_cache") || len(p[4]) != 2 || !isHex(p[4]) {
		return false
	}
	digits := func(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }
	return digits(p[3]) && (p[1] == "user_data" || strings.HasPrefix(p[1], "user_data#") && digits(p[1][10:]))
}

// Only unwrap known web runtime locations. Unknown application folders
// (even when named Cache) do not inherit the browser cleanup rules.
func embeddedCache(dir string) string {
	parts := strings.Split(dir, "/")
	for j, part := range parts {
		switch part {
		case "xweb", "xwebwebview", "webview", "webview2", "ebwebview", "wmpf", "radiumwmpf", "wmpfdata", "qqbrowser", "qqnt", "user data", "userdata", "default", "webviewdata", "webviewprofile", "wmpf_data", "appdata", "profiles", "xwebprofile", "webviewcache":
			continue
		case "cache", "code cache", "gpucache", "shadercache", "grshadercache", "dawncache", "dawngraphitecache", "dawnwebgpucache", "graphitecache", "graphitedawncache":
			return strings.Join(parts[j:], "/")
		}
		if j == 0 || strings.Trim(part, "0123456789.") != "" {
			return ""
		}
	}
	return ""
}

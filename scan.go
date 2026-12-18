package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type category struct{ ID, Title, Hint string }

var categories = []category{
	{"ads", "AdsPower", "网页、脚本与图形缓存"},
	{"bit", "比特指纹浏览器", "网页、脚本与图形缓存"},
	{"temp", "临时文件", "超过 48 小时的临时文件、7 天前的日志"},
	{"dump", "崩溃转储", "7 天前的 Windows 错误转储"},
	{"gpu", "DirectX 着色器缓存", "下次启动游戏时会重新编译"},
	{"chrome", "Google Chrome", "网页、脚本与图形缓存"},
	{"edge", "Microsoft Edge", "网页、脚本与图形缓存"},
	{"kernel", "蓝屏与内核转储", "7 天前的 MEMORY.DMP、Minidump 和 LiveKernelReports 转储"},
	{"reports", "错误报告存档", "7 天前的 .wer 和报告元数据，保留待发送报告"},
	{"servicing", "系统维护日志", "14 天前的 CBS 归档和 DISM 旧日志"},
	{"thumb", "资源管理器缩略图", "已关闭的缩略图缓存，浏览文件夹时重新生成"},
	{"shaders", "显卡渲染缓存", "7 天前的 NVIDIA、AMD 着色器缓存"},
	{"packages", "npm 与 pip 下载缓存", "30 天前的包缓存，下次安装可能需要联网"},
	{"wechat", "微信", "网页与小程序渲染缓存，保留聊天记录与附件"},
	{"qq", "QQ", "网页与图形缓存，保留聊天记录与附件"},
	{"telegram", "Telegram", "媒体缓存需单独选择，可能需要联网重新下载"},
	{"discord", "Discord", "网页、脚本与图形缓存"},
	{"slack", "Slack", "网页、脚本与图形缓存"},
	{"vscode", "Visual Studio Code", "网页、脚本与图形缓存，保留项目和设置"},
}

type source struct{ Kind, Path string }
type group struct {
	category
	Roots                 []string
	Total, Bytes          int64
	Files, Skipped, Links int
	Blocked               string
	Backups, Kernels      int64
}
type item struct {
	ID           int
	Kind, Path   string
	Profile      bool
	Single       string
	Total, Bytes int64
	Files        int
	candidates   []candidate
}
type candidate struct {
	path                    string
	size, modified, created int64
}
type disk struct {
	Name        string
	Free, Total uint64
}
type report struct {
	Groups []*group
	Items  []*item
	Disks  []disk
	scanIssues
}
type progress func(string, int)
type layout struct{ home, local, roaming, system, programData, programFiles string }

func sources(l layout, extra []source) []source {
	var roots []source
	add := func(kind, base string, names ...string) {
		if base == "" {
			return
		}
		for _, name := range names {
			roots = append(roots, source{kind, filepath.Join(base, filepath.FromSlash(name))})
		}
	}
	for _, base := range []string{l.local, l.roaming, l.home} {
		add("ads", base, "adspower_global", "adspower", "AdsPower Global", "AdsPower Browser", "AdsPowerGlobal", ".adspower_global", ".adspower", "adspower_local")
		add("bit", base, "BitBrowser", "BitBrowser Global", "BitBrowserGlobal", "比特浏览器", "比特指纹浏览器", ".bitbrowser", "BitBrowserCache")
	}
	for _, base := range []string{l.local, l.roaming} {
		add("wechat", base, "Tencent/WeChat", "Tencent/Weixin", "Tencent/xwechat", "WeChat", "Weixin")
		add("qq", base, "Tencent/QQ", "Tencent/QQNT", "QQ", "QQNT")
		add("telegram", base, "Telegram Desktop")
	}
	add("telegram", l.local, "Packages/TelegramMessengerLLP.TelegramDesktop_t4vj0pshhgkwm/LocalCache/Roaming/Telegram Desktop")
	add("discord", l.roaming, "discord")
	add("slack", l.roaming, "Slack")
	add("vscode", l.roaming, "Code")
	add("chrome", l.local, "Google/Chrome/User Data")
	add("edge", l.local, "Microsoft/Edge/User Data")
	add("gpu", l.local, "D3DSCache")
	add("temp", l.local, "Temp")
	add("temp", l.system, "Temp")
	add("dump", l.local, "CrashDumps")
	for _, base := range []string{l.local, l.programData} {
		add("reports", base, "Microsoft/Windows/WER/ReportArchive")
	}
	add("kernel", l.system, "Minidump", "LiveKernelReports", "MEMORY.DMP")
	add("servicing", l.system, "Logs/CBS", "Logs/DISM")
	add("thumb", l.local, "Microsoft/Windows/Explorer")
	add("shaders", l.local, "NVIDIA/DXCache", "NVIDIA/GLCache", "AMD/DxCache", "AMD/GLCache", "AMD/VkCache")
	add("packages", l.local, "npm-cache/_cacache/content-v2/sha512", "pip/Cache/http-v2")
	add("packages", l.roaming, "npm-cache/_cacache/content-v2/sha512")
	return append(roots, extra...)
}

func fingerprint(kind string) bool { return kind == "ads" || kind == "bit" }
func browser(kind string) bool     { return fingerprint(kind) || kind == "chrome" || kind == "edge" }
func key(path string) string       { return strings.ToLower(filepath.Clean(path)) }
func contains(parent, child string) bool {
	a, b := key(parent), key(child)
	return a == b || strings.HasPrefix(b, strings.TrimSuffix(a, string(filepath.Separator))+string(filepath.Separator))
}

var errLinkedDirectory = errors.New("目录含链接或重解析点")

func safeDirectory(path string) error {
	if !filepath.IsAbs(path) || filepath.Dir(path) == path || !localPath(path) {
		return errors.New("请选择本地磁盘中的子目录")
	}
	for dir := path; filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if err != nil {
			return err
		}
		if linked(info) {
			return errLinkedDirectory
		}
		if !info.IsDir() {
			return errors.New("路径不是目录")
		}
	}
	return nil
}

func addSource(l layout, extra []source, s source) ([]source, error) {
	if !fingerprint(s.Kind) {
		return extra, errors.New("请选择指纹浏览器")
	}
	s.Path = filepath.Clean(strings.Trim(strings.TrimSpace(s.Path), "\""))
	for p := s.Path; filepath.Dir(p) != p; p = filepath.Dir(p) {
		if protected(filepath.Base(p)) || strings.EqualFold(filepath.Base(p), "$Recycle.Bin") || strings.EqualFold(filepath.Base(p), "Windows.old") {
			return extra, errors.New("该路径属于受保护目录，不能加入清理")
		}
	}
	if err := safeDirectory(s.Path); err != nil {
		return extra, err
	}
	for _, base := range []string{l.home, l.local, l.roaming, l.programData, l.system} {
		if base != "" && contains(s.Path, base) {
			return extra, errors.New("范围过大，请选择浏览器专用目录")
		}
	}
	if l.system != "" && contains(l.system, s.Path) {
		return extra, errors.New("不能选择 Windows 系统目录")
	}
	for _, old := range sources(l, extra) {
		if contains(old.Path, s.Path) || contains(s.Path, old.Path) {
			return extra, fmt.Errorf("该路径与扫描范围 %s 重叠，请选择独立目录", old.Path)
		}
	}
	return append(extra, s), nil
}

func scan(ctx context.Context, roots []source, now time.Time, tick progress) *report {
	r := &report{}
	groups := map[string]*group{}
	for _, c := range categories {
		g := &group{category: c}
		r.Groups = append(r.Groups, g)
		groups[c.ID] = g
	}
	var seen []string
	visited := 0
	for _, root := range roots {
		if ctx.Err() != nil {
			break
		}
		g := groups[root.Kind]
		if g == nil {
			continue
		}
		if root.Kind == "kernel" && strings.EqualFold(filepath.Base(root.Path), "MEMORY.DMP") {
			if err := safeDirectory(filepath.Dir(root.Path)); err != nil {
				continue
			}
			info, err := os.Lstat(root.Path)
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					g.Skipped++
					r.issue(root.Path, err)
				}
				continue
			}
			if linked(info) || !info.Mode().IsRegular() {
				g.Skipped++
				if linked(info) {
					g.Links++
				} else {
					r.issue(root.Path, errors.New("非普通文件"))
				}
				continue
			}
			i := &item{ID: len(r.Items) + 1, Kind: g.ID, Path: filepath.Dir(root.Path), Single: root.Path}
			r.Items = append(r.Items, i)
			g.Roots = append(g.Roots, root.Path)
			record(i, g, root.Path, info, now, false)
			visited++
			continue
		}
		if err := safeDirectory(root.Path); err != nil {
			if errors.Is(err, errLinkedDirectory) {
				g.Skipped++
				g.Links++
			} else if !errors.Is(err, fs.ErrNotExist) {
				g.Skipped++
				r.issue(root.Path, err)
			}
			continue
		}
		overlap := false
		for _, p := range seen {
			if contains(p, root.Path) || contains(root.Path, p) {
				overlap = true
				break
			}
		}
		if overlap {
			continue
		}
		seen = append(seen, root.Path)
		g.Roots = append(g.Roots, root.Path)
		tick(g.Title, visited)
		newItem := func(path string, profile bool) *item {
			i := &item{ID: len(r.Items) + 1, Kind: g.ID, Path: path, Profile: profile}
			r.Items = append(r.Items, i)
			return i
		}
		base := newItem(root.Path, false)
		var walk func(string, *item, bool, string)
		walk = func(dir string, i *item, protect bool, section string) {
			if ctx.Err() != nil {
				return
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				g.Skipped++
				r.issue(dir, err)
				return
			}
			if browser(g.ID) && !protect && !i.Profile && isEnvironment(dir, entries, fingerprint(g.ID), dir == root.Path) {
				i = newItem(dir, true)
			}
			for _, d := range entries {
				if ctx.Err() != nil {
					return
				}
				path := filepath.Join(dir, d.Name())
				info, err := d.Info()
				if err != nil || linked(info) {
					g.Skipped++
					if err == nil {
						g.Links++
					}
					if err != nil {
						r.issue(path, err)
					}
					continue
				}
				if info.IsDir() {
					next := section
					if fingerprint(g.ID) && next == "" {
						next = retainedSection(d.Name())
					}
					walk(path, i, protect || protected(d.Name()) || next != "" || (g.ID == "temp" && appDataName(d.Name())), next)
					continue
				}
				if !info.Mode().IsRegular() {
					continue
				}
				visited++
				if visited%512 == 0 {
					tick(g.Title, visited)
				}
				switch section {
				case "backup":
					g.Backups += info.Size()
				case "kernel":
					g.Kernels += info.Size()
				}
				record(i, g, path, info, now, protect)
			}
		}
		walk(root.Path, base, false, "")
	}
	sort.SliceStable(r.Items, func(a, b int) bool { return r.Items[a].Total > r.Items[b].Total })
	r.Disks = volumes(seen)
	markBusy(r.Groups)
	return r
}
func record(i *item, g *group, path string, info os.FileInfo, now time.Time, protect bool) {
	size := info.Size()
	i.Total += size
	g.Total += size
	if protect || size <= 0 || !eligible(i, path, info.ModTime(), now) {
		return
	}
	i.Bytes += size
	g.Bytes += size
	i.Files++
	g.Files++
	i.candidates = append(i.candidates, candidate{path, size, info.ModTime().UnixNano(), creation(info)})
}
func retainedSection(name string) string {
	n := strings.ToLower(name)
	switch n {
	case "backup", "backups", "snapshots", "备份", "cache_backup", "cachebackup", "cachebackups":
		return "backup"
	case "kernels", "kernel", "browserkernel", "browserkernels", "browsercore", "browsercores", "内核":
		return "kernel"
	}
	if strings.HasPrefix(n, "backup_") || strings.HasSuffix(n, "_backup") {
		return "backup"
	}
	if strings.HasPrefix(n, "chrome_") && len(n) > 7 && strings.Trim(n[7:], "0123456789.") == "" {
		return "kernel"
	}
	return ""
}
func protected(name string) bool {
	if retainedSection(name) != "" {
		return true
	}
	switch strings.ToLower(name) {
	case "msg", "msgattach", "filestorage", "msgfile", "message", "messages", "db_storage", "msg_attach", "nt_data", "filerecv", "image", "pic", "video", "audio", "ptt", "files", "chat", "chats", "file_recv", "chatlogs", "databases", "extension rules", "sync extension settings", "shared dictionary", "plugin data", "extensions", "extension state", "local extension settings", "indexeddb", "local storage", "session storage", "service worker", "sessions", "storage", "network", "downloads", "backup", "backups", "sync data", "file system", "webstorage", "snapshots":
		return true
	}
	return false
}
func isEnvironment(dir string, entries []os.DirEntry, fingerprint, root bool) bool {
	name := strings.ToLower(filepath.Base(dir))
	standard := name == "default" || strings.HasPrefix(name, "profile ") || name == "guest profile"
	for _, e := range entries {
		switch strings.ToLower(e.Name()) {
		case "default":
			// Count the environment's sibling files (Local State, shaders, etc.)
			// together with its Default profile.
			if fingerprint && e.IsDir() && !root {
				return true
			}
		case "preferences", "prefs.js":
			if (!root || standard || strings.EqualFold(e.Name(), "prefs.js")) && e.Type().IsRegular() {
				return true
			}
		case "cache", "code cache", "gpucache":
			if standard && e.IsDir() {
				return true
			}
		}
	}
	return false
}

func eligible(i *item, path string, modified, now time.Time) bool {
	name := strings.ToLower(filepath.Base(path))
	ext := filepath.Ext(name)
	switch i.Kind {
	case "temp":
		if ext == ".tmp" || ext == ".temp" {
			return now.Sub(modified) >= 48*time.Hour
		}
		return now.Sub(modified) >= 7*24*time.Hour && (ext == ".log" || ext == ".etl" || ext == ".dmp")
	case "reports":
		return now.Sub(modified) >= 7*24*time.Hour && (name == "report.wer" || strings.HasSuffix(name, ".werinternalmetadata.xml") || ext == ".dmp" || ext == ".mdmp" || ext == ".hdmp")
	case "servicing":
		if now.Sub(modified) < 14*24*time.Hour || filepath.Dir(path) != i.Path {
			return false
		}
		if strings.EqualFold(filepath.Base(i.Path), "DISM") {
			return name == "dism.log.bak"
		}
		return strings.HasPrefix(name, "cbspersist_") && (ext == ".cab" || ext == ".log")
	case "thumb":
		return filepath.Dir(path) == i.Path && strings.HasPrefix(name, "thumbcache_") && ext == ".db"
	case "shaders":
		return now.Sub(modified) >= 7*24*time.Hour && (ext == ".bin" || ext == ".toc" || ext == ".dxcache" || ext == ".glcache" || ext == ".vkcache" || ext == ".nvph" || ext == ".nvpc")
	case "packages":
		if now.Sub(modified) < 30*24*time.Hour {
			return false
		}
		if strings.EqualFold(filepath.Base(i.Path), "sha512") {
			return len(name) == 124 && isHex(name)
		}
		key := strings.TrimSuffix(name, ".body")
		return len(key) == 56 && isHex(key)
	case "dump", "kernel":
		return now.Sub(modified) >= 7*24*time.Hour && (ext == ".dmp" || ext == ".mdmp" || ext == ".hdmp")
	case "gpu":
		return ext == ".bin" || ext == ".idx" || ext == ".cache" || ext == ".toc"
	}
	if !guarded(i.Kind) {
		return false
	}
	rel, err := filepath.Rel(i.Path, path)
	if err != nil || !filepath.IsLocal(rel) {
		return false
	}
	dir := strings.ToLower(filepath.ToSlash(filepath.Dir(rel)))
	if i.Kind == "telegram" {
		return telegramPayload(dir, name)
	}
	if i.Kind == "wechat" || i.Kind == "qq" {
		dir = embeddedCache(dir)
	}
	if first, rest, ok := strings.Cut(dir, "/"); ok && i.Profile && (first == "default" || strings.HasPrefix(first, "profile ")) {
		dir = rest
	}
	dir = strings.TrimSuffix(dir, "/index-dir")
	switch dir {
	case "cache/cache_data", "code cache/js_wasm", "graphitecache", "dawnwebgpucache/cache_data", "shadercache/cache_data", "gpucache/cache_data", "code cache/js", "code cache/wasm", "code cache/webui_js", "gpucache", "dawncache", "dawngraphitecache", "dawnwebgpucache", "shadercache", "grshadercache", "graphitedawncache", "media cache":
		return cacheFile(name)
	case "cache":
		// Never classify the profile container as a disk cache.
		return i.Profile && cacheFile(name)
	case "cache2/entries":
		return i.Profile && len(name) == 40 && isHex(name)
	}
	return false
}
func isHex(s string) bool { return len(s) > 0 && strings.Trim(s, "0123456789abcdef") == "" }
func cacheFile(name string) bool {
	if name == "index" || name == "the-real-index" || name == "data_0" || name == "data_1" || name == "data_2" || name == "data_3" {
		return true
	}
	if strings.HasPrefix(name, "f_") && len(name) == 8 {
		return isHex(name[2:])
	}
	return len(name) == 18 && isHex(name[:16]) && (name[16:] == "_0" || name[16:] == "_1" || name[16:] == "_s")
}

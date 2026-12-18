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
	{"temp", "临时文件", "7 天前的临时文件与日志"},
	{"dump", "崩溃转储", "7 天前的 Windows 错误转储"},
	{"gpu", "DirectX 着色器缓存", "下次启动游戏时会重新编译"},
	{"chrome", "Google Chrome", "网页、脚本与图形缓存"},
	{"edge", "Microsoft Edge", "网页、脚本与图形缓存"},
}

type source struct{ Kind, Path string }
type group struct {
	category
	Roots          []string
	Total, Bytes   int64
	Files, Skipped int
	Blocked        string
}
type item struct {
	ID           int
	Kind, Path   string
	Profile      bool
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
	Groups   []*group
	Items    []*item
	Disks    []disk
	Warnings []string
}
type progress func(string, int)
type layout struct{ home, local, roaming, system, programData string }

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
	add("chrome", l.local, "Google/Chrome/User Data")
	add("edge", l.local, "Microsoft/Edge/User Data")
	add("gpu", l.local, "D3DSCache")
	add("temp", l.local, "Temp")
	add("temp", l.system, "Temp")
	add("dump", l.local, "CrashDumps", "Microsoft/Windows/WER")
	add("dump", l.programData, "Microsoft/Windows/WER")
	return append(roots, extra...)
}

func fingerprint(kind string) bool { return kind == "ads" || kind == "bit" }
func browser(kind string) bool     { return fingerprint(kind) || kind == "chrome" || kind == "edge" }
func key(path string) string       { return strings.ToLower(filepath.Clean(path)) }
func contains(parent, child string) bool {
	a, b := key(parent), key(child)
	return a == b || strings.HasPrefix(b, a+string(filepath.Separator))
}

func safeDirectory(path string) error {
	if !filepath.IsAbs(path) || filepath.Dir(path) == path || !localPath(path) {
		return errors.New("请选择本地磁盘中的子目录")
	}
	for dir := path; filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() || linked(info) {
			return errors.New("目录含链接或重解析点")
		}
	}
	return nil
}

func addSource(l layout, extra []source, s source) ([]source, error) {
	if !fingerprint(s.Kind) {
		return extra, errors.New("请选择指纹浏览器")
	}
	s.Path = filepath.Clean(strings.Trim(strings.TrimSpace(s.Path), "\""))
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
		if err := safeDirectory(root.Path); err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				g.Skipped++
				r.warn(root.Path, err)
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
		var walk func(string, *item, bool)
		walk = func(dir string, i *item, protect bool) {
			if ctx.Err() != nil {
				return
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				g.Skipped++
				r.warn(dir, err)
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
					if err != nil {
						r.warn(path, err)
					}
					continue
				}
				if info.IsDir() {
					walk(path, i, protect || protected(d.Name()))
					continue
				}
				if !info.Mode().IsRegular() {
					continue
				}
				visited++
				if visited%512 == 0 {
					tick(g.Title, visited)
				}
				size := info.Size()
				i.Total += size
				g.Total += size
				if protect || size <= 0 || !eligible(i, path, info.ModTime(), now) {
					continue
				}
				i.Bytes += size
				g.Bytes += size
				i.Files++
				g.Files++
				i.candidates = append(i.candidates, candidate{path, size, info.ModTime().UnixNano(), creation(info)})
			}
		}
		walk(root.Path, base, false)
	}
	sort.SliceStable(r.Items, func(a, b int) bool { return r.Items[a].Total > r.Items[b].Total })
	r.Disks = volumes(seen)
	markBusy(r.Groups)
	return r
}
func (r *report) warn(path string, err error) {
	if len(r.Warnings) < 8 {
		r.Warnings = append(r.Warnings, path+" · "+err.Error())
	}
}
func protected(name string) bool {
	switch strings.ToLower(name) {
	case "extensions", "extension state", "local extension settings", "indexeddb", "local storage", "session storage", "service worker", "sessions", "storage", "network", "downloads", "backup", "backups", "sync data", "file system", "webstorage", "snapshots":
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
			if (!root || standard) && e.Type().IsRegular() {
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
		return now.Sub(modified) >= 7*24*time.Hour && (ext == ".tmp" || ext == ".temp" || ext == ".log" || ext == ".etl" || ext == ".dmp")
	case "dump":
		return now.Sub(modified) >= 7*24*time.Hour && (ext == ".dmp" || ext == ".mdmp" || ext == ".hdmp")
	case "gpu":
		return ext == ".bin" || ext == ".idx" || ext == ".cache" || ext == ".toc"
	}
	if !browser(i.Kind) {
		return false
	}
	rel, err := filepath.Rel(i.Path, path)
	if err != nil || !filepath.IsLocal(rel) {
		return false
	}
	dir := strings.ToLower(filepath.ToSlash(filepath.Dir(rel)))
	if first, rest, ok := strings.Cut(dir, "/"); ok && i.Profile && (first == "default" || strings.HasPrefix(first, "profile ")) {
		dir = rest
	}
	dir = strings.TrimSuffix(dir, "/index-dir")
	switch dir {
	case "cache/cache_data", "code cache/js", "code cache/wasm", "code cache/webui_js", "gpucache", "dawncache", "dawngraphitecache", "dawnwebgpucache", "shadercache", "grshadercache", "graphitedawncache", "media cache":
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

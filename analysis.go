package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Disk inventory is a read-only index. Its IDs never enter the cleanup plan.
// Only directory summaries and files >=100 MiB are retained, not every filename.
type folder struct {
	ID, Parent    int
	Path          string
	Total, Direct int64
	Files         int
	children      []int
	Unreadable    bool `json:",omitempty"`
}
type location struct {
	Path, Label string
	Total       int64
	Folder      int
}
type analysis struct {
	Roots             []folder
	Large, Highlights []location
	Found             []source
	Unknown           []string
	Links, Files      int
	SystemDenied      int
	SystemPaths       []string
	scanIssues
	At    string
	nodes []*folder
}
type listing struct {
	Current       folder
	Rows          []folder
	Count, Offset int
}

func (a *analysis) page(id, offset int) (*listing, error) {
	if a == nil || id < 0 || id >= len(a.nodes) || offset < 0 {
		return nil, errors.New("请重新分析磁盘")
	}
	n := a.nodes[id]
	if offset > len(n.children) {
		return nil, errors.New("目录页已失效")
	}
	p := &listing{Current: *n, Count: len(n.children), Offset: offset}
	for _, index := range n.children[offset:min(offset+80, len(n.children))] {
		p.Rows = append(p.Rows, *a.nodes[index])
	}
	return p, nil
}

// Keep system access denials separate from unrelated failures. Only classify
// after a real permission error. Never change how directories are traversed.
func (a *analysis) readIssue(l layout, path string, err error) {
	if errors.Is(err, os.ErrPermission) && l.systemLocation(path) {
		a.SystemDenied++
		if len(a.SystemPaths) < maxIssueExamples {
			a.SystemPaths = append(a.SystemPaths, path)
		}
		return
	}
	a.issue(path, err)
}

func (l layout) systemLocation(path string) bool {
	under := func(base string, parts ...string) bool {
		return base != "" && contains(filepath.Join(base, filepath.Join(parts...)), path)
	}
	for _, name := range []string{"Windows Defender Advanced Threat Protection", "Windows Defender"} {
		if under(l.programFiles, name) || under(l.programData, "Microsoft", name) {
			return true
		}
	}
	return under(l.programData, "Microsoft", "Windows", "SystemData") ||
		under(filepath.VolumeName(path)+string(filepath.Separator), "System Volume Information")
}

func (a *analysis) largest(rows []location, limit int) []location {
	sort.Slice(rows, func(i, j int) bool { return rows[i].Total > rows[j].Total })
	return rows[:min(limit, len(rows))]
}

var normalizeBrand = strings.NewReplacer(" ", "", "_", "", "-", "", ".", "")

func brand(name string) string {
	n := normalizeBrand.Replace(strings.ToLower(name))
	for _, suffix := range []string{"", "global", "local", "browser", "cache", "data", "userdata", "globalcache", "browsercache", "globalprofiles", "localcache", "environment", "environments", "profile", "缓存目录", "环境", "环境缓存", "浏览器缓存", "globaldata", "profiles", "缓存", "数据"} {
		switch strings.TrimSuffix(n, suffix) {
		case "adspower", "adspowerbrowser":
			return "ads"
		case "bitbrowser", "比特浏览器", "比特指纹浏览器":
			return "bit"
		}
	}
	return ""
}

func highlight(name string) string {
	switch name {
	case "windows.old":
		return "旧版 Windows"
	case "$recycle.bin":
		return "回收站"
	case "winsxs":
		return "Windows 组件存储"
	case "softwaredistribution":
		return "Windows 更新"
	case "deliveryoptimization":
		return "传递优化"
	case "node_modules":
		return "项目依赖"
	case "docker", "dockerdesktop":
		return "Docker"
	case "npm-cache", "_cacache":
		return "npm 缓存"
	case "pip":
		return "Python 工具目录"
	case "wechat files", "xwechat_files", "weixin", "wechat", "xwechat":
		return "微信"
	case "tencent files", "qq", "qqnt":
		return "QQ"
	case "telegram desktop":
		return "Telegram"
	case "downloads":
		return "下载目录"
	}
	return ""
}
func systemFile(name string) string {
	switch name {
	case "hiberfil.sys":
		return "休眠文件"
	case "pagefile.sys", "swapfile.sys":
		return "虚拟内存"
	case "memory.dmp":
		return "系统崩溃转储"
	}
	return ""
}
func blockedDiscovery(name string) bool {
	switch name {
	case "windows.old", "$recycle.bin", "system volume information", "node_modules", ".git", "windows", "temp", "backup", "backups", "备份", "archive", "archives", "desktop.ini", "chrome", "edge", "edgewebview", "webview2", "ebwebview":
		return true
	}
	return protected(name)
}

func inventory(ctx context.Context, drives []string, l layout, tick progress) *analysis {
	return indexDrives(ctx, drives, l, tick, false)
}

// Startup discovery shares the inventory evidence rules but does not keep
// the directory tree, collect file sizes or descend into excluded subtrees.
func indexDrives(ctx context.Context, drives []string, l layout, tick progress, discoverOnly bool) *analysis {
	a := &analysis{}
	known := map[string]bool{}
	if discoverOnly {
		for _, s := range sources(l, nil) {
			known[key(s.Path)] = true
		}
	}
	// Treat a folder with a product name as a lead, not as proof. Require
	// browser structure below it before adding a scan source.
	var walk func(string, int, bool, bool) (*folder, bool)
	walk = func(path string, parent int, blocked, inside bool) (*folder, bool) {
		node := &folder{ID: len(a.nodes), Parent: parent, Path: path}
		if !discoverOnly {
			a.nodes = append(a.nodes, node)
		}
		name := strings.ToLower(filepath.Base(path))
		if parent >= 0 {
			blocked = blocked || blockedDiscovery(name) || strings.EqualFold(path, l.system)
			if strings.EqualFold(filepath.Base(filepath.Dir(l.home)), "Users") && strings.EqualFold(filepath.Dir(path), filepath.Dir(l.home)) && !strings.EqualFold(path, l.home) {
				blocked = true
			}
		}
		if discoverOnly && (blocked || known[key(path)]) {
			return node, false
		}
		file, err := os.Open(path)
		if err != nil {
			a.readIssue(l, path, err)
			node.Unreadable = true
			return node, false
		}
		defer file.Close()
		kind := ""
		if !blocked && !inside && parent >= 0 {
			kind = brand(name)
		}
		var localState, hasDefault, defaultEvidence, preferences, cache, evidence, listed bool
		for ctx.Err() == nil {
			entries, readErr := file.ReadDir(512)
			listed = listed || len(entries) > 0
			for _, e := range entries {
				if ctx.Err() != nil {
					return node, false
				}
				if discoverOnly && !e.IsDir() && !strings.EqualFold(e.Name(), "Local State") && !strings.EqualFold(e.Name(), "Preferences") && !strings.EqualFold(e.Name(), "prefs.js") {
					continue
				}
				info, err := e.Info()
				if err != nil {
					a.readIssue(l, filepath.Join(path, e.Name()), err)
					continue
				}
				if linked(info) {
					a.Links++
					continue
				}
				lower := strings.ToLower(e.Name())
				if info.IsDir() {
					switch lower {
					case "default":
						hasDefault = true
					case "cache", "code cache", "gpucache", "cache2", "cache_data":
						cache = true
					}
					child, proof := walk(filepath.Join(path, e.Name()), node.ID, blocked, inside || kind != "")
					if lower == "default" && proof {
						defaultEvidence = true
					}
					if !discoverOnly {
						node.children = append(node.children, child.ID)
					}
					node.Total += child.Total
					node.Files += child.Files
					evidence = evidence || proof
					continue
				}
				if !info.Mode().IsRegular() {
					continue
				}
				switch lower {
				case "local state":
					localState = true
				case "preferences", "prefs.js":
					preferences = true
				}
				if discoverOnly {
					continue
				}
				size := info.Size()
				node.Direct += size
				node.Total += size
				node.Files++
				a.Files++
				if a.Files%1024 == 0 {
					tick(path, a.Files)
				}
				label := systemFile(lower)
				if size >= 100<<20 || label != "" {
					row := location{filepath.Join(path, e.Name()), label, size, node.ID}
					if size >= 100<<20 {
						a.Large = append(a.Large, row)
						if len(a.Large) > 1000 {
							a.Large = a.largest(a.Large, 500)
						}
					}
					if label != "" {
						a.Highlights = append(a.Highlights, row)
					}
				}
			}
			if readErr != nil {
				if !errors.Is(readErr, io.EOF) {
					a.readIssue(l, path, readErr)
					node.Unreadable = !listed
				}
				break
			}
		}
		if !discoverOnly {
			sort.Slice(node.children, func(i, j int) bool { return a.nodes[node.children[i]].Total > a.nodes[node.children[j]].Total })
			if label := highlight(name); label != "" && node.Total > 0 {
				a.Highlights = append(a.Highlights, location{path, label, node.Total, node.ID})
				if len(a.Highlights) > 500 {
					a.Highlights = a.largest(a.Highlights, 200)
				}
			}
		}
		if blocked {
			return node, false
		}
		profile := localState && hasDefault || preferences && cache || name == "default" && cache
		evidence = evidence || profile
		if kind != "" && evidence {
			a.Found = append(a.Found, source{kind, path})
		} else if !discoverOnly && !inside && kind == "" && parent >= 0 && hasDefault && (localState || defaultEvidence) {
			if len(a.Unknown) < 1000 {
				a.Unknown = append(a.Unknown, path)
			}
		}
		return node, evidence
	}
	for _, root := range drives {
		if ctx.Err() != nil {
			break
		}
		tick(root, a.Files)
		n, _ := walk(root, -1, false, false)
		a.Roots = append(a.Roots, *n)
	}
	a.Large = a.largest(a.Large, 500)
	a.Highlights = a.largest(a.Highlights, 200)
	a.At = time.Now().Format("15:04:05")
	return a
}

// Only fixed drive roots supplied by the OS are valid scan requests.
func chooseDrives(available []string, requested string) ([]string, error) {
	if requested == "" && len(available) > 0 {
		return available, nil
	}
	for _, d := range available {
		if requested == d {
			return []string{d}, nil
		}
	}
	return nil, errors.New("所选磁盘不可用，请检查本地固定磁盘")
}
func mergeDiscovered(l layout, extra, previous []source, drives []string, a *analysis) []source {
	var keep []source
	for _, s := range previous {
		refreshed := false
		for _, d := range drives {
			if contains(d, s.Path) {
				refreshed = true
				break
			}
		}
		if !refreshed {
			keep = append(keep, s)
		}
	}
	known := append(sources(l, extra), keep...)
	overlaps := func(path string) bool {
		for _, s := range known {
			if contains(s.Path, path) || contains(path, s.Path) {
				return true
			}
		}
		return false
	}
	found := a.Found[:0]
	for _, s := range a.Found {
		if overlaps(s.Path) {
			continue
		}
		if err := safeDirectory(s.Path); err != nil {
			a.readIssue(l, s.Path, err)
			continue
		}
		found = append(found, s)
		known = append(known, s)
	}
	a.Found = found
	unknown := a.Unknown[:0]
	for _, path := range a.Unknown {
		if !overlaps(path) {
			unknown = append(unknown, path)
		}
	}
	a.Unknown = unknown
	return append(keep, found...)
}

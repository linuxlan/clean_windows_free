package main

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"time"
)

type request struct {
	Op, Kind, Path         string
	IDs                    []int
	Version, Index, Offset int
	Confirm                bool
}
type state struct {
	Phase, Label      string
	Count, Version    int
	Report            *report
	Result            *result
	Extra, Discovered []source
	Drives            []string
	AppData           string
	Analysis          *analysis
	Page              *listing
	Admin             bool
	AccessNote        string
	Stale, Searching  bool
	BusyApps          map[string]string
	Catalog           *catalog
}
type session struct {
	mu sync.Mutex
	state
	layout     layout
	cancel     context.CancelFunc
	search     <-chan *analysis
	stopSearch context.CancelFunc
	elevate    func() error
	quit       func()
	open       func(string) error
	installed  func(context.Context) *catalog
	launch     func(string, application) error
}

func (s *session) snapshot() state {
	if s.cancel != nil || s.Phase == "elevating" {
		return state{Phase: s.Phase, Label: s.Label, Count: s.Count, Version: s.Version, Result: s.Result}
	}
	return s.state
}
func (s *session) call(q request) (state, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch q.Op {
	case "status":
		return s.snapshot(), nil
	case "stop":
		if s.cancel != nil && q.Version == s.Version {
			s.cancel()
			if s.Searching {
				s.stopSearch()
				s.search, s.Searching = nil, false
			}
		}
		return s.snapshot(), nil
	}
	if s.cancel != nil || s.Phase == "elevating" || q.Version != s.Version {
		return state{}, errors.New("操作状态已改变，请稍后重试")
	}
	var items []*item
	var paths []string
	phase := "scan"
	switch q.Op {
	case "elevate":
		if !q.Confirm || s.Admin || s.elevate == nil || s.quit == nil || s.Report == nil {
			return state{}, errors.New("当前不能申请管理员权限")
		}
		// Keep the old version, scan and selection intact on cancellation.
		s.Phase = "elevating"
		go func() {
			err := s.elevate()
			if err == nil {
				s.quit()
				return
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			s.Phase = "ready"
			s.AccessNote = accessNote(err)
		}()
		return s.snapshot(), nil
	case "availability":
		return state{BusyApps: running()}, nil
	case "scan":
		if s.Version == 0 && len(s.Drives) > 0 {
			ctx, stop := context.WithCancel(context.Background())
			ch := make(chan *analysis, 1)
			s.search, s.stopSearch, s.Searching = ch, stop, true
			go func(l layout, drives []string) {
				ch <- indexDrives(ctx, drives, l, func(string, int) {}, true)
			}(s.layout, s.Drives)
		}
	case "discovery":
		if !s.Searching {
			return s.snapshot(), nil
		}
		select {
		case a := <-s.search:
			s.stopSearch()
			s.search, s.Searching = nil, false
			merged := mergeDiscovered(s.layout, s.Extra, s.Discovered, nil, a)
			if len(merged) == len(s.Discovered) {
				return s.snapshot(), nil
			}
			s.Discovered = merged
		default:
			return state{Searching: true}, nil
		}
	case "browse", "locate":
		p, err := s.Analysis.page(q.Index, q.Offset)
		if err != nil {
			return state{}, err
		}
		if q.Op == "browse" {
			s.Page = p
			return state{Page: p}, nil
		}
		path := p.Current.Path
		if filepath.Dir(path) != path {
			if err := safeDirectory(path); err != nil {
				return state{}, err
			}
		} else if _, err := chooseDrives(s.Drives, path); err != nil {
			return state{}, err
		}
		return state{}, s.open(path)
	case "programs":
		phase = "programs"
	case "system":
		switch q.Kind {
		case "cleanup", "storage", "apps", "recycle":
			return state{}, s.launch(q.Kind, application{})
		}
		return state{}, errors.New("不支持此操作")
	case "uninstall", "appfolder", "measure":
		app, err := s.Catalog.get(q.Index)
		if err != nil {
			return state{}, err
		}
		if q.Op == "uninstall" {
			if !q.Confirm || protectApp(app) || app.Method == "protected" {
				return state{}, errors.New("未确认或应用受保护")
			}
			return state{}, s.launch("uninstall", app)
		}
		if err := safeDirectory(app.Path); err != nil {
			return state{}, err
		}
		if q.Op == "appfolder" {
			return state{}, s.open(app.Path)
		}
		paths = []string{app.Path}
		phase = "measure"
	case "analyze":
		var err error
		if q.Kind == "appdata" {
			if err = safeDirectory(s.AppData); err != nil {
				return state{}, err
			}
			paths = []string{s.AppData}
		} else {
			paths, err = chooseDrives(s.Drives, q.Path)
			if err != nil {
				return state{}, err
			}
		}
		if q.Kind == "all" && s.Searching {
			s.stopSearch()
			s.search, s.Searching = nil, false
		}
		phase = "analyze"
	case "add":
		for _, d := range s.Discovered {
			if contains(d.Path, q.Path) || contains(q.Path, d.Path) {
				return state{}, errors.New("此目录已在深度扫描范围内")
			}
		}
		extra, err := addSource(s.layout, s.Extra, source{q.Kind, q.Path})
		if err != nil {
			return state{}, err
		}
		s.Extra = extra
	case "remove":
		if q.Index < 0 || q.Index >= len(s.Extra) {
			return state{}, errors.New("目录不存在")
		}
		s.Extra = append(s.Extra[:q.Index:q.Index], s.Extra[q.Index+1:]...)
	case "open":
		if s.Report != nil {
			for _, i := range s.Report.Items {
				if i.ID == q.Index {
					if err := safeDirectory(i.Path); err != nil {
						return state{}, err
					}
					return state{}, s.open(i.Path)
				}
			}
		}
		return state{}, errors.New("请重新扫描")
	case "clean":
		if !q.Confirm {
			return state{}, errors.New("请先确认清理")
		}
		var err error
		items, err = plan(s.Report, q.IDs)
		if err != nil {
			return state{}, err
		}
		phase = "clean"
	default:
		return state{}, errors.New("不支持此操作")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.Phase = phase
	s.Label = ""
	s.Count = 0
	if q.Op != "discovery" {
		s.Result = nil
	}
	s.Version++
	go s.work(ctx, phase, items, paths)
	return s.snapshot(), nil
}
func (s *session) work(ctx context.Context, phase string, items []*item, paths []string) {
	tick := func(label string, count int) { s.mu.Lock(); defer s.mu.Unlock(); s.Label = label; s.Count = count }
	var a *analysis
	var c *catalog
	var r *report
	discovered := s.Discovered
	if phase == "programs" {
		c = s.installed(ctx)
	} else if phase == "analyze" || phase == "measure" {
		a = inventory(ctx, paths, s.layout, tick)
		if ctx.Err() == nil && phase == "analyze" {
			discovered = mergeDiscovered(s.layout, s.Extra, discovered, paths, a)
			s.mu.Lock()
			s.Phase = "matching"
			s.Label = ""
			s.Count = 0
			s.mu.Unlock()
		}
		if phase == "measure" {
			a.Unknown = nil
			a.Found = nil
		}
	} else if phase == "clean" {
		for _, i := range items {
			paths = append(paths, i.Path)
		}
		before := volumes(paths)
		res := clean(ctx, items, tick)
		res.Before = before
		s.mu.Lock()
		s.Result = &res
		s.Stale = s.Analysis != nil
		s.Phase = "rescan"
		s.Count = 0
		s.Label = ""
		s.cancel()
		ctx, s.cancel = context.WithCancel(context.Background())
		s.mu.Unlock()
	}
	if ctx.Err() == nil && phase != "programs" && phase != "measure" {
		roots := append(sources(s.layout, s.Extra), discovered...)
		r = scan(ctx, roots, time.Now(), tick)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		s.Phase = "stopped"
		if phase == "clean" || phase == "scan" {
			s.Report = nil
		}
	} else {
		if a != nil {
			s.Analysis = a
			s.Stale = false
			if len(a.Roots) > 0 {
				s.Page, _ = a.page(a.Roots[0].ID, 0)
			}
		}
		if c != nil {
			if s.Stale {
				s.Catalog = c
			} else {
				s.Catalog = c.measured(s.Analysis)
			}
		} else if a != nil || phase == "clean" {
			if s.Stale {
				s.Catalog = s.Catalog.measured(nil)
			} else {
				s.Catalog = s.Catalog.measured(a)
			}
		}
		if r != nil {
			s.Report = r
			s.Discovered = discovered
		}
		s.Phase = "ready"
	}
	s.cancel()
	s.cancel = nil
}

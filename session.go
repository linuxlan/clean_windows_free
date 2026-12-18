package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

type request struct {
	Op, Kind, Path string
	IDs            []int
	Version, Index int
	Confirm        bool
}
type state struct {
	Phase, Label   string
	Count, Version int
	Report         *report
	Result         *result
	Extra          []source
}
type session struct {
	mu sync.Mutex
	state
	layout layout
	cancel context.CancelFunc
	open   func(string) error
}

func (s *session) call(q request) (state, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch q.Op {
	case "status":
		return s.state, nil
	case "stop":
		if s.cancel != nil {
			s.cancel()
		}
		return s.state, nil
	}
	if s.cancel != nil || q.Version != s.Version {
		return state{}, errors.New("操作状态已改变，请稍后重试")
	}
	var items []*item
	switch q.Op {
	case "scan":
	case "add":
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
	default:
		return state{}, errors.New("不支持此操作")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.state = state{Version: s.Version + 1, Phase: "scan", Extra: s.Extra}
	if len(items) > 0 {
		s.Phase = "clean"
	}
	go s.work(ctx, items, sources(s.layout, s.Extra))
	return s.state, nil
}
func (s *session) work(ctx context.Context, items []*item, roots []source) {
	tick := func(label string, count int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.Label = label
		s.Count = count
	}
	if len(items) > 0 {
		paths := make([]string, len(items))
		for j, i := range items {
			paths[j] = i.Path
		}
		before := volumes(paths)
		res := clean(ctx, items, tick)
		res.Before = before
		s.mu.Lock()
		s.Result = &res
		s.Phase = "rescan"
		s.Count = 0
		s.Label = ""
		s.cancel()
		ctx, s.cancel = context.WithCancel(context.Background())
		s.mu.Unlock()
	}
	r := scan(ctx, roots, time.Now(), tick)
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		s.Phase = "stopped"
	} else {
		s.Report = r
		s.Phase = "ready"
	}
	s.cancel()
	s.cancel = nil
}

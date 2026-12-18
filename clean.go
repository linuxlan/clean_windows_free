package main

import (
	"context"
	"errors"
	"time"
)

type result struct {
	Before         []disk
	Bytes          int64
	Files, Skipped int
	Issues         []string
	Denied         int
	Stopped        bool
}

func plan(r *report, ids []int) ([]*item, error) {
	if r == nil || len(ids) == 0 {
		return nil, errors.New("请先扫描并选择要清理的项目")
	}
	want := map[int]bool{}
	for _, id := range ids {
		want[id] = true
	}
	blocked := map[string]bool{}
	for _, g := range r.Groups {
		blocked[g.ID] = g.Blocked != ""
	}
	var items []*item
	for _, i := range r.Items {
		if want[i.ID] && i.Files > 0 && !blocked[i.Kind] {
			items = append(items, i)
			delete(want, i.ID)
		}
	}
	if len(want) > 0 {
		return nil, errors.New("选择已失效，请重新扫描")
	}
	return items, nil
}

// Only the application's private scan snapshot supplies paths for deletion.
func clean(ctx context.Context, items []*item, tick progress) result {
	var out result
	var failures scanIssues
	var checked time.Time
	started := map[string]bool{}
	var busy map[string]string
	skip := func(path, reason string) {
		out.Skipped++
		if len(out.Issues) < 6 {
			out.Issues = append(out.Issues, path+" · "+reason)
		}
	}
	for _, i := range items {
		for _, f := range i.candidates {
			if ctx.Err() != nil {
				out.Stopped = true
				return out
			}
			if guarded(i.Kind) && (!started[i.Kind] || time.Since(checked) > time.Second) {
				started[i.Kind] = true
				busy = running()
				checked = time.Now()
			}
			if msg := busy[i.Kind]; msg != "" {
				skip(f.path, msg)
				continue
			}
			if (out.Files+out.Skipped)%128 == 0 {
				tick("正在清理", out.Files+out.Skipped)
			}
			if err := removeChecked(f); err != nil {
				skip(f.path, failures.classify(err))
				out.Denied = failures.Denied
				continue
			}
			out.Files++
			out.Bytes += f.size
		}
	}
	return out
}
func markBusy(groups []*group) {
	busy := running()
	for _, g := range groups {
		g.Blocked = busy[g.ID]
	}
}

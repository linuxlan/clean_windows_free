package main

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"
)

func TestStartAccess(t *testing.T) {
	for _, tc := range []struct {
		name         string
		admin, child bool
		requestError error
		requests     int
		exit         bool
		note         string
	}{
		{"consent", false, false, nil, 1, true, ""},
		{"cancel", false, false, errCancelled, 1, false, "取消授权"},
		{"blocked", false, false, errors.New("failed"), 1, false, "普通模式"},
		{"different user", false, false, errDifferentUser, 1, false, "账号不同"},
		{"already elevated", true, false, nil, 0, false, ""},
		{"ready child", true, true, nil, 0, false, ""},
		{"no elevation loop", false, true, nil, 0, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count := 0
			exit, note := startAccess(tc.admin, tc.child, func() error { count++; return tc.requestError })
			if count != tc.requests || exit != tc.exit || !strings.Contains(note, tc.note) {
				t.Fatal(count, exit, note)
			}
		})
	}
}

func TestRetryElevation(t *testing.T) {
	grant := make(chan error, 1)
	quit := make(chan bool, 1)
	r := &report{}
	s := session{state: state{Phase: "ready", Version: 5, Report: r, Admin: true}, elevate: func() error { return <-grant }, quit: func() { quit <- true }}
	q := request{Op: "elevate", Version: 5, Confirm: true}
	if _, e := s.call(q); e == nil {
		t.Fatal("unexpected retry when elevated")
	}
	s.Admin = false
	if _, e := s.call(request{Op: "elevate", Version: 5}); e == nil {
		t.Fatal("retry missing confirmation")
	}
	if _, e := s.call(request{Op: "elevate", Version: 4, Confirm: true}); e == nil {
		t.Fatal("stale retry")
	}
	if st, e := s.call(q); e != nil || st.Phase != "elevating" {
		t.Fatal(st, e)
	}
	if _, e := s.call(q); e == nil {
		t.Fatal("duplicate elevation request")
	}
	grant <- errCancelled
	for i := 0; ; i++ {
		st, _ := s.call(request{Op: "status"})
		if st.Phase == "ready" {
			if st.Version != 5 || st.Report != r || st.Admin || !strings.Contains(st.AccessNote, "取消授权") {
				t.Fatal(st)
			}
			break
		}
		if i >= 1000 {
			t.Fatal("cancel timeout")
		}
		time.Sleep(time.Millisecond)
	}
	if _, e := s.call(q); e != nil {
		t.Fatal(e)
	}
	grant <- nil
	select {
	case <-quit:
	case <-time.After(time.Second):
		t.Fatal("original process did not yield")
	}
}
func TestPermissionDiagnostics(t *testing.T) {
	var s scanIssues
	const path = "C:/Windows/Temp"
	for range 372 {
		s.issue(path, &fs.PathError{Op: "open", Path: path, Err: fs.ErrPermission})
	}
	s.issue(path, fs.ErrNotExist)
	s.issue(path, errors.New("非普通文件"))
	if s.Denied != 372 || s.Missing != 1 || s.Other != 1 || len(s.Warnings) != maxIssueExamples || s.Warnings[0] != "访问受限 · "+path {
		t.Fatal(s)
	}
}

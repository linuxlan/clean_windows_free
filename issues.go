package main

import (
	"errors"
	"fmt"
	"io/fs"
	"syscall"
)

const maxIssueExamples = 64

// Totals cover every error, even when the UI sample list is full.
type scanIssues struct {
	Denied, Locked, Missing, Other int
	Warnings                       []string
}

func (s *scanIssues) classify(err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		s.Denied++
		return "访问受限"
	case errors.Is(err, fs.ErrNotExist):
		s.Missing++
		return "文件已移动或删除"
	case sharingViolation(err):
		s.Locked++
		return "文件正在使用"
	default:
		s.Other++
		var code syscall.Errno
		if errors.As(err, &code) {
			return fmt.Sprintf("系统错误 %d", code)
		}
		var pe *fs.PathError
		if errors.As(err, &pe) {
			return "无法读取"
		}
		return err.Error()
	}
}

func (s *scanIssues) issue(path string, err error) {
	reason := s.classify(err)
	if len(s.Warnings) < maxIssueExamples {
		s.Warnings = append(s.Warnings, reason+" · "+path)
	}
}

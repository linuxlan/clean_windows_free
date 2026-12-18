//go:build !windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func creation(i os.FileInfo) int64 { return int64(i.Sys().(*syscall.Stat_t).Ino) }
func linked(i os.FileInfo) bool    { return i.Mode()&os.ModeSymlink != 0 }
func localPath(string) bool        { return true }
func running() map[string]string   { return nil }
func volumes([]string) []disk      { return nil }
func removeChecked(f candidate) error {
	if err := safeDirectory(filepath.Dir(f.path)); err != nil {
		return err
	}
	i, err := os.Lstat(f.path)
	if err != nil {
		return err
	}
	if !i.Mode().IsRegular() || creation(i) != f.created || i.Size() != f.size || i.ModTime().UnixNano() != f.modified || i.Sys().(*syscall.Stat_t).Nlink != 1 {
		return errors.New("changed")
	}
	return os.Remove(f.path)
}
func fixedDrives() []string { return nil }

func sharingViolation(err error) bool { return errors.Is(err, syscall.EBUSY) }

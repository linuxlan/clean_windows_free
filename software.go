package main

import (
	"errors"
	"regexp"
	"strings"
)

type application struct {
	Name, Publisher, Version, Path, Scope, Date string
	Estimate                                    int64
	Method                                      string
	// Native identities are never accepted from the frontend.
	identity, target string
}
type catalog struct {
	Sizes    map[int]int64
	Folders  map[int]int
	Apps     []application
	Warnings []string
}

func (c *catalog) get(index int) (application, error) {
	if c == nil || index < 0 || index >= len(c.Apps) {
		return application{}, errors.New("请刷新软件列表")
	}
	return c.Apps[index], nil
}

var productCode = regexp.MustCompile("(?i)^\\{[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}\\}$")

func protectApp(a application) bool {
	n := normalizeBrand.Replace(strings.ToLower(a.Name + " " + a.Publisher + " " + a.Path))
	for _, marker := range []string{"adspower", "bitbrowser", "比特浏览器", "比特指纹", "sunbrowser", "flowerbrowser"} {
		if strings.Contains(n, marker) {
			return true
		}
	}
	return false
}
func (c *catalog) add(a application) {
	if protectApp(a) {
		a.Method = "protected"
		a.target = ""
	}
	if a.Method == "" {
		a.Method = "settings"
	}
	c.Apps = append(c.Apps, a)
}
func (c *catalog) verify(old application) error {
	if protectApp(old) || old.Method == "protected" {
		return errors.New("指纹浏览器受保护，净盘不卸载它")
	}
	for _, a := range c.Apps {
		if a.identity == old.identity && a == old {
			return nil
		}
	}
	return errors.New("软件信息已改变，请刷新列表后重试")
}

// Match only exact installation directory paths. A shared folder can appear
// more than once, so these measurements are not added into one grand total.
func (c *catalog) measured(a *analysis) *catalog {
	if c == nil {
		return nil
	}
	out := *c
	out.Sizes = map[int]int64{}
	out.Folders = map[int]int{}
	if a == nil {
		return &out
	}
	wanted := map[string][]int{}
	for i, app := range c.Apps {
		if app.Path != "" {
			k := key(app.Path)
			wanted[k] = append(wanted[k], i)
		}
	}
	for _, n := range a.nodes {
		if !n.unreadable {
			for _, id := range wanted[key(n.Path)] {
				out.Sizes[id] = n.Total
				out.Folders[id] = n.ID
			}
		}
	}
	return &out
}

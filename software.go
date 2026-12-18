package main

import (
	"errors"
	"regexp"
	"strings"
)

type application struct {
	Name, Publisher, Version, Path, Scope, Date string
	Estimate                                    int64
	Method, Kind                                string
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

func applicationKind(a application) string {
	n := normalizeBrand.Replace(strings.ToLower(a.Name + " " + a.Publisher + " " + a.Path + " " + a.target))
	display := normalizeBrand.Replace(strings.ToLower(a.Name))
	switch {
	case strings.Contains(n, "adspower"), strings.Contains(n, "sunbrowser"), strings.Contains(n, "flowerbrowser"):
		return "ads"
	case strings.Contains(n, "bitbrowser"), strings.Contains(n, "比特浏览器"), strings.Contains(n, "比特指纹"):
		return "bit"
	case strings.Contains(display, "telegramdesktop"), display == "telegram":
		return "telegram"
	case strings.HasPrefix(display, "wechat"), strings.HasPrefix(display, "微信"), strings.HasPrefix(display, "weixin"), strings.Contains(display, "tencentwechat"), strings.Contains(display, "tencentweixin"):
		return "wechat"
	case qqDisplay.MatchString(display):
		return "qq"
	case display == "discord", display == "slack":
		return display
	case display == "googlechrome":
		return "chrome"
	case display == "microsoftedge":
		return "edge"
	case strings.Contains(display, "visualstudiocode"):
		return "vscode"
	}
	return ""
}

var qqDisplay = regexp.MustCompile(`^(腾讯|tencent)?qq(nt)?($|[0-9(（]|电脑版|版本|windows)`)

func protectApp(a application) bool {
	switch applicationKind(a) {
	case "ads", "bit", "wechat", "qq", "telegram":
		return true
	}
	return false
}
func (c *catalog) add(a application) {
	a.Kind = applicationKind(a)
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
		return errors.New("此软件的账号和数据受保护，净盘不卸载它")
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

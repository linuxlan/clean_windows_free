---
name: 净盘
description: Windows 本地磁盘清理及指纹浏览器环境排行
colors:
  primary: "#087565"
  ink: "#192d38"
  muted: "#526575"
  canvas: "#f5f8f9"
  paper: "#ffffff"
  divider: "#dde6e8"
  warning: "#93440b"
typography:
  body:
    fontFamily: Segoe UI, Microsoft YaHei UI, PingFang SC, sans-serif
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.5
rounded:
  control: 7px
  panel: 13px
spacing:
  gap: 12px
  page: 32px
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.paper}"
    rounded: "{rounded.control}"
    padding: 11px 20px
---

## Overview

按磁盘、项目、环境三个层次展示占用。清理前能核对目录和文件数，清理后显示实际删除结果。

## Colors

深青标识可清容量、已选状态和主要动作。蓝灰表示已用容量，浅灰表示剩余空间。警告须带原因。

## Typography

中文使用系统字体，容量采用等宽数字，向右对齐。环境名称下保留可换行的本地路径。

## Components

顶部切换页面，底部始终显示选择总额。清理前用确认对话框展示全部选中项。错误和跳过信息直接显示在结果上方。

## Layout

内容宽度上限 1150px。在窄窗口优先保留名称、可清容量和复选框。环境排行保留两列容量以便比较。

2.0 在 785px 及以下将导航放在第二行。分析页用占比条和数字呈现目录大小，文件夹图标打开资源管理器。软件列表注明容量来自登记还是目录统计。分析和软件管理页面不提供批量删除按钮。

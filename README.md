# 净盘 2.2.1

适用于 Windows 10/11 的便携式清理工具。常见的 Intel 或 AMD 电脑运行 `JingPan-x64.exe`，Windows on ARM 电脑运行 `JingPan-ARM64.exe`。双击即可启动。若提示缺少运行时，请从 [Microsoft 官网](https://developer.microsoft.com/microsoft-edge/webview2/) 安装 WebView2 Evergreen Runtime。

## 首次打开与授权

双击 EXE 后，如果当前进程还没有管理员权限，净盘会请求一次 [Windows 管理员授权](https://learn.microsoft.com/windows/win32/api/shellapi/nf-shellapi-shellexecutew)。标题栏和首页会标明当前模式。

- **选择「是」** 后，净盘以管理员权限重新启动并扫描，可尝试读取 Windows 临时文件和错误报告。授权不会自动删除文件，清理仍需单独确认。
- **选择「否」或关闭授权弹窗** 后，净盘继续使用普通模式，仍可分析磁盘和清理可访问的缓存。首页的「申请管理员权限并重扫」可再次请求授权。拒绝重试会保留当前结果和勾选。授权成功会开启新会话，手动路径、勾选和旧分析结果会重置。
- 已有管理员权限时会直接进入管理员模式。系统策略可能影响是否显示弹窗。为避免误清理其他人的 AppData，若授权时使用不同的 Windows 账号，净盘会回到原账号的普通模式。
- 权限不足、文件占用、已移动或删除等原因分别统计，全盘分析会单独列出无法访问的 Windows Defender、SystemData 和 System Volume Information 系统路径。系统路径和其他异常各显示最多 64 条示例，计数不受此上限影响。打不开的目录显示「未知」，相关容量可能未计入上级目录。管理员也可能无法访问受保护的文件，请保留这些项目，无需修改系统权限。跳过的数量不代表删除失败的数量。

## 获取 Windows 版本

登录 GitHub 后打开 [Windows 构建记录](https://github.com/linuxlan/clean_windows_free/actions/workflows/windows.yml)，选择最近一次成功的构建，在 Artifacts 中下载 `JingPan-Windows` 并解压。压缩包内的 `SHA256SUMS.txt` 可用于核对两个 EXE 的校验值。

<details>
<summary>查看界面（示例数据）</summary>

![空间清理](https://raw.githubusercontent.com/linuxlan/clean_windows_free/main/previews/space-demo.png)
![普通模式下的权限提示](https://raw.githubusercontent.com/linuxlan/clean_windows_free/main/previews/access-demo.png)
![环境排行](https://raw.githubusercontent.com/linuxlan/clean_windows_free/main/previews/rank-demo.png)

![AppData 分析](https://raw.githubusercontent.com/linuxlan/clean_windows_free/main/previews/appdata-demo.png)
![深度清理](https://raw.githubusercontent.com/linuxlan/clean_windows_free/main/previews/windows-demo.png)
![软件管理](https://raw.githubusercontent.com/linuxlan/clean_windows_free/main/previews/apps-demo.png)

</details>

## 先找出空间用在哪里

启动时先检查常用清理位置，同时在后台查找本地固定磁盘上的 AdsPower 和比特浏览器环境。已勾选项目或正在确认时，后台发现的目录将延后合并。点「全盘分析与浏览器深扫」可遍历所有本地固定磁盘。也可以在「全盘分析」选择单个盘符。分析只读取文件属性，不删除文件。可随时停止。

- 「目录占用」按累计大小排序，点目录名称逐层展开，文件夹按钮打开资源管理器。当前层文件大小单独列出。
- 「分析 AppData」使用当前登录用户的个人目录。若登录名对应 `C:\Users\Admin`，就会分析 `C:\Users\Admin\AppData` 下的 Local、LocalLow 和 Roaming。页面上方按大小列出此目录下可清理的软件缓存。点「清理缓存」只处理该目录内匹配的文件。其他磁盘上的同款软件数据不会加入。
- 「大文件」列出扫描范围内最大的 500 个不小于 100 MB 的文件，可切换到 500 MB 或 1 GB。只提供定位。
- 「系统与应用」按名称标出更新、回收站、休眠与虚拟内存、微信、QQ、Telegram、Docker、项目依赖等常见位置，最多显示 200 项。目录之间可能嵌套。系统文件不提供直接删除。
- 分析结果按文件逻辑长度汇总，硬链接可能重复计算，权限、重解析点、压缩和稀疏文件会使结果与卷占用不同。普通清理完成后自动复测可用空间和候选文件，整盘排行需要重新分析。

## 管理已安装的软件

「软件管理」读取 Windows 注册的桌面软件，并通过固定的只读 PowerShell 查询列出当前用户的可移除主应用包。查询不可用时仍显示桌面软件。如果只找到支持的软件数据目录，列表会标记「仅数据」，仍可清理已识别的缓存，不提供卸载操作。

支持搜索名称、发布者和路径，按大小、名称或安装日期排序。登记大小由软件提供。全盘分析会根据安装路径匹配目录实测值，也可以点击「分析」单独统计有安装路径的软件。若软件共用一个目录，统计包含其中其他文件。安装目录通常不含分散在 AppData 中的用户数据。

卸载独立于清理，必须逐项确认。净盘对识别到的 AdsPower、比特浏览器、微信、QQ 和 Telegram 禁用卸载，提供缓存清理入口。软件列表可按可清缓存大小排序，数据目录按同款软件汇总，指纹浏览器可以直接查看环境排行。管理员模式下的卸载操作统一转到 Windows 应用设置。普通模式下，已验证的 MSI 产品代码或符合限制的独立卸载程序由系统交互式启动。其余软件通过「去设置卸载」打开 Windows 应用列表，请核对名称后操作。不会执行静默卸载命令或自行删除安装目录。其他软件卸载时可能移除其账号配置和数据，请先备份。启动卸载程序不表示卸载成功，完成后请刷新软件。

## 首次清理

1. 打开净盘，等首页显示可清理大小。点「推荐清理」查看目前可操作的软件和预计释放量。推荐范围只包含已识别且未检测到运行中的软件缓存，跳过 Telegram、系统日志和转储。也可在任意一款软件旁点「清理缓存」，只处理这款软件。
2. 如提示软件正在使用，点「退出指引」。保存工作并关闭所有浏览器环境，再在屏幕右下角右键点击软件图标，选择退出。净盘会等待退出、自动复扫并请你确认，不会强行结束进程。
3. 在「环境排行」按总占用或可清缓存降序排列，可搜索本地目录名或环境 ID。点文件夹图标可在资源管理器中定位。只选想清缓存的环境。常规清理和环境排行共用选择，进入其他页面会清空选择，底部「清空选择」可重置。
4. 如果是自行勾选，点「清理所选」。展开「核对所选目录」。确认后直接删除文件，不经过回收站。停止操作只能中止余下任务。清理后自动复扫，展示删除的文件大小、跳过的项目与各盘可用空间变化。
5. 要移除整个环境，请先核对账号、同步和备份，再使用相应浏览器的环境管理功能。净盘不删除环境，不连接云端，也不从目录名推断线上账号。

## 微信、QQ 与 Telegram

- 微信、QQ 只清理 AppData 中已识别的网页、脚本和图形缓存。保留账号、聊天数据库、语音、照片、视频、收发文件以及其他未识别的数据。聊天附件即使很大，也不会加入推荐清理。
- Telegram Desktop 媒体请单独选择。推荐清理和常规全选都会跳过它。清理前请另存重要媒体。再次查看可能需要联网，原消息失效或无权访问时可能无法重新下载。仅匹配 [Telegram Desktop 账号缓存路径](https://github.com/telegramdesktop/tdesktop/blob/dev/Telegram/SourceFiles/storage/storage_account.cpp) 下符合[缓存分片格式](https://github.com/desktop-app/lib_storage/blob/master/storage/cache/storage_cache_database_object.cpp)的文件。保留账号、设置、索引以及自行保存的下载文件。
- 软件版本和路径不同可能导致识别不全。显示 0 B 时，净盘会保留未知文件。请勿自行删除 AppData、tdata 或整个软件目录。清理规则不针对登录凭据，软件自身的会话到期或安全验证仍可能要求重新登录。

## 找不到环境时

程序在当前用户的 Local、Roaming 和用户主目录下查找常用目录名，如 `adspower_global` 和 `BitBrowser`。启动后还会在后台查找迁移的环境。若需再次检查，点「扫描目录 → 深度扫描」。扫描在固定盘中结合产品目录名和浏览器环境特征识别迁移的缓存。识别出的目录会加入本次扫描，归属不明确的候选目录会自动跳过。如有需要，可在「扫描目录」中核实后手动加入。也可打开原浏览器复制实际路径，然后完全退出浏览器，在「扫描目录」中粘贴。手动目录只在本次运行中有效。只接受本地固定磁盘上的独立目录，不能与已有扫描范围重叠。

- [AdsPower 缓存设置](https://help.adspower.com/docs/personal_settings) 位于「设置 → 本地设置 → 缓存设置」。可用文件夹按钮打开缓存目录。
- [比特浏览器缓存设置](https://www.bitbrowser.cn/blog/rhqcbtllqdbd_ydsjhc_) 位于「系统设置 → 基础设置 → 浏览器缓存」。
- 请选择包含各环境文件夹的专用目录。不要选择盘符、整个用户目录或单独的 Cache_Data 子目录。

## 统计与清理范围

| 类别 | 允许清理的文件 |
| --- | --- |
| AdsPower、比特、Chrome、Edge | 已识别的网页磁盘缓存、编译脚本、图形缓存等。需同时匹配缓存路径和文件名格式 |
| 微信、QQ、Discord、Slack、Visual Studio Code | 已识别的网页、脚本与图形缓存 |
| Telegram Desktop | user_data 或多账号目录中缓存的媒体分片，需单独选择 |
| 用户及 Windows 临时目录 | 已满 48 小时的 .tmp、.temp 和已满 7 天的 .log、.etl、.dmp |
| 崩溃转储 | 已满 7 天的 .dmp、.mdmp、.hdmp。排查故障时请保留 |
| DirectX | D3DSCache 内的 .bin、.idx、.cache、.toc |

深度清理单独勾选。可处理已满 7 天的系统转储和错误报告存档、已满 14 天的 CBS 归档和 DISM 旧日志、资源管理器缩略图、已满 7 天的部分显卡缓存以及已满 30 天的 npm 与 pip 下载缓存。正在排查系统问题时请保留日志和转储。离线开发时请保留包缓存。

受系统管理的项目通过 [Windows 磁盘清理](https://learn.microsoft.com/windows-server/administration/windows-commands/cleanmgr) 或 [存储设置](https://support.microsoft.com/en-us/windows/experience/storage-filemanagement/free-up-drive-space-in-windows) 处理。净盘不直接删除 WinSxS、Windows.old 或更新数据库。清理旧系统可能失去系统回退能力。回收站入口只打开系统窗口。

浏览器部分不清除 Cookie、登录数据库、扩展、浏览历史、IndexedDB、站点存储或整个环境。缓存可重新生成，首次加载时可能稍慢。程序不会强制结束进程。不同浏览器版本的目录和进程名可能不同，清理前仍应主动关闭浏览器。

总占用是扫描范围内可读取文件的逻辑大小之和，包含不清理的文件，不代表完整安装体积。环境按本地 Default、Profile、Preferences 等目录结构和标记识别。共享内核、未识别的环境和备份可能只计入目录总量。加密、压缩或非标准布局可能显示为 0 个环境或 0 B 可清缓存。磁盘压缩、稀疏文件、硬链接、后台写入和占用中的文件都会影响实际释放量。

全盘分析与清理清单独立。净盘不自动清空回收站，不清理下载目录。程序跳过重解析点，删除前复核文件路径、时间、大小和链接数。无权限、只读、独占打开失败或属性发生变化的候选项会跳过。扫描清单只保存在进程内存中。界面使用本机 WebView2，普通模式与管理员模式的运行时数据分别存放在 `%LOCALAPPDATA%\JingPan\WebView2` 和 `%LOCALAPPDATA%\JingPan\WebView2-Admin`。

## 从源码构建

需 Go 1.26.4 或兼容版本。macOS 或 Linux 可在项目根目录运行 `./build.sh`，输出在 dist。Windows x64 下也可在 PowerShell 中直接构建。

```powershell
go generate .
go test ./...
go build -trimpath -ldflags="-s -w -H windowsgui" -o JingPan.exe .
```

macOS 端可运行 `go test -race -cover ./...`。已安装 Python Playwright 和 Google Chrome 时，运行 `python3 tests/ui_smoke.py`，在临时目录使用合成数据检查自动发现环境、推荐清理、AppData 清理范围、聊天软件保护提示、软件列表与卸载确认、退出等待和复扫。可设置 UI_CAPTURES 指向现有文件夹保存截图。非 Windows 测试使用替代文件操作，无法覆盖实际的 Windows 文件句柄删除和 WebView2 启动。

本版本未进行代码签名，Windows 授权弹窗可能显示未知发布者。请核对来源和校验值后再授权。第三方许可证见 THIRD_PARTY_NOTICES.txt。

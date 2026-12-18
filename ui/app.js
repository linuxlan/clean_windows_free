;(() => {
  'use strict'
  const $ = (selector) => document.querySelector(selector)
  const content = $('#content'),
    bottom = $('#bottom'),
    modal = $('#modal')
  const paths = {
    refresh: 'M20 10a8 8 0 1 0-1 7M20 4v6h-6',
    folder:
      'M2 19V5a1 1 0 0 1 1-1h6l3 3h9a1 1 0 0 1 1 1v11a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1ZM3 10h18',
    drive:
      'M2 15 5 5h14l3 10M3 14h18q1 0 1 1v4q0 1-1 1H3q-1 0-1-1v-4q0-1 1-1ZM6 17h1m3 0h1',
    ads: 'M2 18 10 4q2-3 4 0l8 14q1 2-2 2h-4L10 9m-3 4 4 7H4q-3 0-2-2',
    bit: 'M6 3h8q8 1 4 8 6 6-2 10H6ZM10 7v10h5q3-1 0-4h-5m0-3h4q2-1 0-3h-4',
    chat: 'M4 17c-6-6-1-14 7-14s13 7 9 13q-3 5-11 4l-6 2zM7 11h.1m4 0h.1m4 0h.1',
    send: 'M2 10 22 3l-5 18-6-5-3 3v-6zM8 13l9-6-6 9',
    temp: 'M5 3h10l4 4v5m-5-9v6h5M5 3v18h5m10-4a4 4 0 1 0 0 .1M16 15v2l1 1',
    dump: 'M6 2h9l5 5v15H4V2h2m8 0v6h6m-8 3v4m0 3v.1',
    gpu: 'M5 5h14v14H5ZM9 9h6v6H9ZM9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3m14-6h3m-3 6h3',
    chrome:
      'M22 12a10 10 0 1 0 0 .1M16 12a4 4 0 1 0 0 .1M12 8h9m-6 7-4 7M8 14 3 6',
    edge: 'M21 16A10 10 0 1 1 22 11Q21 17 12 14q-5-2 1-5Q6 8 6 15q2 8 15 1Z',
    down: 'm6 9 6 6 6-6',
    up: 'm6 15 6-6 6 6',
    clean: 'm14 10 7-7M3 15l6-6q2-2 4 0l3 3q2 2 0 4l-5 5H3Zm4-3 7 6',
  }
  const icon = (key) =>
    `<svg aria-hidden="true" class="${key}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="${paths[key]}"/></svg>`
  const esc = (s) =>
    String(s)
      .replaceAll('&', '&amp;')
      .replaceAll('<', '&lt;')
      .replaceAll('>', '&gt;')
      .replaceAll('"', '&quot;')
  const amt = (n) => n.toLocaleString('zh-CN')
  function bytes(n) {
    let u = 0
    while (n >= 1024 && u < 5) {
      n /= 1024
      u++
    }
    return (
      Number(n.toFixed(n >= 100 ? 1 : 2)) +
      ' ' +
      ['B', 'KB', 'MB', 'GB', 'TB', 'PB'][u]
    )
  }
  const sum = (items, k = 'Bytes') => items.reduce((t, i) => t + i[k], 0)
  let state = { Version: 0 },
    tab = 'home',
    search = '',
    kind = '',
    sort = 'Total',
    limit = 80
  let pending = false,
    timer,
    feedback
  const selected = new Set(),
    expanded = new Set()
  const items = () => state.Report?.Items || []
  const groups = () => state.Report?.Groups || []
  const group = (id) => groups().find((g) => g.ID === id)
  const ofKind = (id) => items().filter((i) => i.Kind === id)
  const enabled = (i) => i.Bytes > 0 && !group(i.Kind).Blocked
  const checked = () => items().filter((i) => selected.has(i.ID))
  const busy = () =>
    [
      'scan',
      'elevating',
      'clean',
      'rescan',
      'programs',
      'measure',
      'analyze',
      'matching',
    ].includes(state.Phase)

  const deepKinds = [
    'kernel',
    'reports',
    'servicing',
    'thumb',
    'shaders',
    'packages',
  ]
  const regularItems = () =>
    items().filter((i) => !deepKinds.includes(i.Kind) && i.Kind !== 'telegram')
  let mode = 'tree',
    drive = '',
    threshold = 100,
    appFilter = '',
    appOrder = 'size',
    appLimit = 60
  const actionIcons = {
    wechat: 'chat',
    qq: 'chat',
    telegram: 'send',
    discord: 'chat',
    slack: 'chat',
    vscode: 'folder',
    kernel: 'dump',
    reports: 'dump',
    servicing: 'temp',
    thumb: 'folder',
    shaders: 'gpu',
    packages: 'folder',
  }
  const shortPath = (path) => path.split(/[\\/]/).filter(Boolean).at(-1) || path
  const fingerprints = ['ads', 'bit']
  const clientKinds = [
    ...fingerprints,
    'wechat',
    'qq',
    'telegram',
    'slack',
    'discord',
    'vscode',
    'chrome',
    'edge',
  ]
  const recommended = () =>
    items().filter(
      (i) =>
        clientKinds.includes(i.Kind) && i.Kind !== 'telegram' && enabled(i),
    )
  const cacheAction = (g, root = '') =>
    g?.Bytes
      ? `<button class="link quick" data-cache="${g.ID}" data-root="${esc(root)}">${g.Blocked ? '退出指引' : '清理缓存'}</button>`
      : ''
  function folderActions(path) {
    const here = path.toLowerCase()
    if (
      here !== state.AppData.toLowerCase() &&
      !groups().some((g) => g.Roots?.some((p) => p.toLowerCase() === here))
    )
      return ''
    const rows = groups()
      .filter((g) => clientKinds.includes(g.ID))
      .map((g) => ({ g, matches: cacheItems(g.ID, path) }))
      .filter((r) => r.matches.length)
      .sort((a, b) => sum(b.matches) - sum(a.matches))
    if (!rows.length) return ''
    return `<div class="panel scoped"><b>此目录下可清理的软件缓存</b>${rows.map(({ g, matches }) => `<div class="pathline"><span>${g.Title}</span><b class="cache right">${bytes(sum(matches))}</b>${cacheAction(g, path)}</div>`).join('')}</div>`
  }
  function cacheItems(id, root = '') {
    const prefix = root.toLowerCase()
    return ofKind(id).filter(
      (i) =>
        i.Bytes &&
        (!root ||
          i.Path.toLowerCase() === prefix ||
          i.Path.toLowerCase().startsWith(prefix + '/') ||
          i.Path.toLowerCase().startsWith(prefix + '\\')),
    )
  }
  function advice() {
    const ready = recommended()
    const locked = groups()
      .filter((g) => g.Blocked && g.Bytes)
      .sort((a, b) => b.Bytes - a.Bytes)[0]
    const tip = locked
      ? `${locked.Title} 需先退出，还可清 ${bytes(locked.Bytes)}。${cacheAction(locked)}`
      : state.Searching
        ? '正在后台查找本地磁盘上的浏览器环境…'
        : '保留账号、聊天记录和浏览器环境。Telegram 媒体请单独选择。'
    return `<div class="suggestion"><div><b>${ready.length ? '建议先清理 ' + new Set(ready.map((i) => i.Kind)).size + ' 款软件的缓存' : '当前没有可推荐清理的软件缓存'}</b><small>${tip}</small></div>
    ${ready.length ? `<button class="primary" id="recommend">${icon('clean')}推荐清理 · ${bytes(sum(ready))}</button>` : `<button class="outline" data-analyze="all">查找大文件</button>`}</div>`
  }
  function relatedApp(a) {
    const g = group(a.Kind)
    if (!g) return ''
    const fp = fingerprints.includes(a.Kind)
    const count = ofKind(a.Kind).filter((i) => i.Profile).length
    return `<div class="related"><span>${fp ? count + ' 个环境 · ' : ''}${g.Roots?.length ? '数据目录 ' + bytes(g.Total) + ' · 可清 ' + bytes(g.Bytes) : state.Searching ? '正在自动查找数据目录…' : '未匹配到数据目录'}</span>
      ${fp && count ? `<button class="link" data-rank="${g.ID}">查看环境</button>` : ''}
      ${cacheAction(g)}
      ${fp && !count && !state.Searching ? '<button class="link" data-analyze="all">重新深扫</button>' : ''}
    </div>`
  }
  function analysisControls() {
    return `<div class="controls scancontrols">
      <select id="drive" aria-label="选择磁盘"><option value="">全部固定磁盘</option>${(state.Drives || []).map((d) => `<option value="${esc(d)}" ${drive === d ? 'selected' : ''}>${esc(d)}</option>`).join('')}</select>
      <button data-analyze="drive" class="primary">${icon('drive')}开始分析</button>
      <button data-analyze="appdata" class="outline" title="${esc(state.AppData)}">分析 AppData</button></div>`
  }
  function locationButton(id) {
    return `<button class="more" title="打开所在目录" aria-label="打开所在目录" data-locate="${id}">${icon('folder')}</button>`
  }
  function contentsPage() {
    const p = state.Page
    if (!p) return ''
    const n = p.Current
    const folders = p.Rows || []
    if (n.Unreadable)
      return `<div class="pathline foldertitle">${n.Parent >= 0 ? `<button class="outline" data-node="${n.Parent}">上一级</button>` : ''}<b class="path">${esc(n.Path)}</b></div><p class="note">无法读取此目录，占用大小未知。</p>`
    return `<div class="pathline foldertitle">
      ${n.Parent >= 0 ? `<button class="outline" data-node="${n.Parent}">上一级</button>` : ''}
      <b class="path">${esc(n.Path)}</b>${locationButton(n.ID)}
      <strong class="num right">${bytes(n.Total)}</strong>
    </div>
    ${folderActions(n.Path)}<p class="note">${amt(n.Files)} 个文件，含子目录 · 当前层文件占用 ${bytes(n.Direct)} · ${amt(p.Count)} 个子目录</p>
    ${
      folders.length
        ? `<div class="panel"><div class="usage head"><span>子目录</span><span>占当前目录</span><span class="num">文件数</span><span class="num">占用</span></div>
    ${folders
      .map((r) => {
        if (r.Unreadable)
          return `<div class="usage"><span class="entry">${icon('folder')}<span class="path">${esc(shortPath(r.Path))}</span></span><span class="dim">未读取</span><span class="num dim">—</span><span class="num dim">未知</span></div>`
        const ratio = n.Total ? (100 * r.Total) / n.Total : 0
        return `<div class="usage">
        <button class="entry" data-node="${r.ID}" title="${esc(r.Path)}">${icon('folder')}<span class="path">${esc(shortPath(r.Path))}</span></button>
        <div class="ratio"><div><i style="width:${ratio}%"></i></div>${ratio.toFixed(1)}%</div>
        <span class="num dim">${amt(r.Files)}</span><b class="num">${bytes(r.Total)}</b>${locationButton(r.ID)}
      </div>`
      })
      .join('')}</div>`
        : '<div class="panel empty">没有可继续展开的子目录，可打开当前目录查看文件。</div>'
    }
    ${
      p.Count > 80
        ? `<div class="line pager"><button class="outline" data-node="${n.ID}" data-offset="${p.Offset - 80}" ${!p.Offset ? 'disabled' : ''}>上一页</button>
    ${p.Offset + 1}–${p.Offset + folders.length} / ${p.Count}
    <button class="outline" data-node="${n.ID}" data-offset="${p.Offset + 80}" ${p.Offset + 80 >= p.Count ? 'disabled' : ''}>下一页</button></div>`
        : ''
    }`
  }
  function rankedLocations(a) {
    const big = mode === 'large'
    const rows = big
      ? (a.Large || []).filter((x) => x.Total >= threshold * 1024 * 1024)
      : a.Highlights || []
    return `<div class="tools"><p class="note">${big ? '所有已分析目录中最大的 500 个文件，可打开所在目录核对。' : '重点目录与系统文件，最多 200 项。部分路径存在包含关系，请勿相加。'}</p>
    ${big ? `<select aria-label="文件大小" id="threshold">${[100, 500, 1024].map((v) => `<option value="${v}" ${v === threshold ? 'selected' : ''}>至少 ${v === 1024 ? '1 GB' : v + ' MB'}</option>`).join('')}</select>` : ''}</div>
    <div class="panel">${
      rows.length
        ? rows
            .map(
              (r) => `<div class="pathline location">
      <div class="path"><b>${esc(r.Label || shortPath(r.Path))}</b><small>${esc(r.Path)}</small></div>
      <b class="num right">${bytes(r.Total)}</b><button class="link" data-node="${r.Folder}">查看目录</button>${locationButton(r.Folder)}
    </div>`,
            )
            .join('')
        : '<div class="empty">当前范围内没有匹配的项目</div>'
    }</div>`
  }
  function analysisView() {
    const a = state.Analysis
    return `<div class="tools"><h1>全盘分析</h1>${analysisControls()}</div>
      ${
        !a
          ? `<div class="panel intro"><h2>找到占空间最大的目录和文件</h2>
        <p class="note">按盘符分析或选择全部固定磁盘，同时查找迁移过的 AdsPower 和比特浏览器环境。分析只读取文件属性，不会删除文件。</p>
        <div class="pathline"><div class="path"><b>当前用户的 AppData</b><small>${esc(state.AppData)} · Local、LocalLow、Roaming</small></div><button data-analyze="appdata" class="link">单独分析</button></div></div>
        <div class="panel disks">${disks()}</div>`
          : `<div class="note">${esc(a.At)} 完成 · ${amt(a.Files)} 个文件 · 跳过 ${amt(a.Links)} 个链接</div>${scanNotice(a)}
      ${state.Stale ? '<div class="notice warn">清理后磁盘内容已变动，请重新分析以更新排行。</div>' : ''}
      ${a.Found?.length || pendingDirs().length ? `<div class="notice">自动匹配 ${a.Found?.length || 0} 个指纹浏览器目录 · 已跳过 ${pendingDirs().length} 个归属不明的目录 <button data-tab="rank" class="link">环境排行</button></div>` : ''}
      <div class="tools subnav"><div class="controls">${[
        ['tree', '目录占用'],
        ['large', '大文件'],
        ['focus', '系统与应用'],
      ]
        .map(
          ([k, title]) =>
            `<button data-mode="${k}" aria-pressed="${mode === k}">${title}</button>`,
        )
        .join('')}</div>
      ${mode === 'tree' && a.Roots.length > 1 ? `<div class="controls">${a.Roots.map((r) => `<button class="outline" data-node="${r.ID}">${esc(r.Path)} · ${r.Unreadable ? '未知' : bytes(r.Total)}</button>`).join('')}</div>` : ''}</div>
      ${mode === 'tree' ? contentsPage() : rankedLocations(a)}
      <p class="note">按可读取文件的逻辑大小统计。硬链接可能重复计数，压缩文件、稀疏文件和受限目录会使结果与实际占用不同。</p>`
      }`
  }
  function windowsView() {
    return `<div class="tools"><div><h1>Windows 深度清理</h1><small>可逐项选择，默认全部保留</small></div></div>
    <div class="panel"><div class="row head"><span></span><span>清理项目</span><span class="num optional">目录占用</span><span class="num">可清理</span></div>
    ${groups()
      .filter((g) => deepKinds.includes(g.ID))
      .map(summaryRow)
      .join('')}</div>
    <p class="note">排查故障期间请保留转储和日志。部分系统文件需要权限或正被占用，净盘会跳过。</p>
    <h2>由 Windows 处理</h2><p class="note">在系统窗口中核对并执行，完成后请重新扫描。删除旧系统后可能无法回退 Windows 版本。</p>
    <div class="panel">${[
      [
        'cleanup',
        '更新缓存和旧系统',
        '打开磁盘清理，选择「清理系统文件」后查看可清项目。',
        '打开磁盘清理',
      ],
      [
        'storage',
        '临时文件和传递优化',
        '在存储设置中核对临时文件，注意保留下载内容。',
        '打开存储设置',
      ],
      [
        'recycle',
        '回收站',
        '先检查是否有需要还原的文件，再决定是否清空。',
        '查看回收站',
      ],
    ]
      .map(
        ([k, t, h, b]) =>
          `<div class="pathline location"><div><b>${t}</b><small>${h}</small></div><button data-system="${k}" class="outline">${b}</button></div>`,
      )
      .join('')}</div>`
  }
  function programsList() {
    const list = [...(state.Catalog?.Apps || [])]
    // Append data-only entries so catalog indices for native actions never change.
    for (const g of groups()) {
      if (
        !clientKinds.includes(g.ID) ||
        !g.Total ||
        list.some((a) => a.Kind === g.ID)
      )
        continue
      list.push({
        Kind: g.ID,
        Name: g.Title,
        Method: 'data',
        Scope: '只识别到数据目录，未匹配安装信息',
        Publisher: '',
        Date: '',
        Path: '',
        Estimate: 0,
      })
    }
    const visible = list
      .map((x, id) => ({ ...x, id, measured: state.Catalog?.Sizes?.[id] }))
      .filter((x) =>
        (
          x.Name +
          ' ' +
          x.Publisher +
          ' ' +
          x.Path +
          ' ' +
          (group(x.Kind)?.Roots || []).join(' ')
        )
          .toLowerCase()
          .includes(appFilter.trim().toLowerCase()),
      )
    if (appOrder === 'Name')
      visible.sort((a, b) => a.Name.localeCompare(b.Name, 'zh-CN'))
    else if (appOrder === 'Date')
      visible.sort((a, b) => b.Date.localeCompare(a.Date))
    else if (appOrder === 'cache')
      visible.sort(
        (a, b) => (group(b.Kind)?.Bytes || 0) - (group(a.Kind)?.Bytes || 0),
      )
    else if (appOrder === 'measured')
      visible.sort((a, b) => (b.measured ?? -1) - (a.measured ?? -1))
    else
      visible.sort(
        (a, b) => (b.measured ?? b.Estimate) - (a.measured ?? a.Estimate),
      )
    return `<p class="note">匹配 ${amt(visible.length)} 款软件。建议先清缓存。数据目录按软件汇总，可能与安装目录重叠。</p>
    <div class="panel">${
      visible
        .slice(0, appLimit)
        .map(
          (a) => `<div class="program">
     <div class="path"><b>${esc(a.Name)}</b><small>${[a.Scope, a.Publisher, a.Version, a.Date].filter(Boolean).map(esc).join(' · ')}</small>${a.Path ? `<small>${esc(a.Path)}</small>` : ''}</div>
     <div class="num"><b>${a.measured != null ? bytes(a.measured) : a.Estimate ? bytes(a.Estimate) : '—'}</b><small>${a.measured != null ? '目录实测' : '登记大小'}</small><small>${a.measured != null && a.Estimate ? '登记 ' + bytes(a.Estimate) : ''}</small></div>
     <div class="controls">
     ${a.Path ? `<button class="more" data-appfolder="${a.id}" title="打开安装目录" aria-label="打开安装目录">${icon('folder')}</button><button class="link" data-measure="${a.id}">分析</button>` : ''}
     ${a.Method === 'data' ? '<span class="dim">仅数据</span>' : a.Method === 'protected' ? '<span class="cache">受保护</span>' : `<button class="outline" data-removeapp="${a.id}">${a.Method === 'settings' ? '去设置卸载' : '卸载'}</button>`}
     </div>${relatedApp(a)}</div>`,
        )
        .join('') || '<div class="empty">没有找到匹配的软件</div>'
    }</div>
    ${visible.length > appLimit ? '<button class="link" id="moreapps">显示更多</button>' : ''}`
  }
  function softwareView() {
    return `<div class="tools"><h1>软件管理</h1><div class="controls">
      <button class="link" data-system="apps">Windows 应用设置</button>
      <button data-analyze="all" class="outline">${icon('drive')}全盘分析</button></div></div>
      ${(state.Catalog?.Warnings || []).map((s) => '<div class="notice warn">' + esc(s) + '</div>').join('')}
      <div class="controls"><input type="search" id="appsearch" placeholder="搜索软件、发布者或目录" aria-label="搜索软件" value="${esc(appFilter)}">
      <select id="apporder" aria-label="软件排序">${[
        ['size', '占用从大到小'],
        ['cache', '按可清缓存大小'],
        ['measured', '按目录实测大小'],
        ['Name', '按名称'],
        ['Date', '最近安装'],
      ]
        .map(
          ([k, t]) =>
            `<option value="${k}" ${k === appOrder ? 'selected' : ''}>${t}</option>`,
        )
        .join('')}</select></div>
      <div id="programlist">${programsList()}</div>`
  }
  function askUninstall(id) {
    const app = state.Catalog.Apps[id]
    if (!app || app.Method === 'protected') return
    const settings = app.Method === 'settings'
    modal.innerHTML = `<h2 id="modalTitle">${settings ? '前往 Windows 应用设置？' : '启动卸载程序？'}</h2>
     <p class="path"><b>${esc(app.Name)}</b><br>${esc(app.Publisher)} · ${esc(app.Version)}</p>
     <p>${settings ? '请在系统列表搜索并核对上述软件，再选择卸载。' : '将启动该软件的交互式卸载程序。'}卸载可能删除软件的账号配置和本地数据，请先备份。</p>
     <div class="line actions"><button id="cancel" autofocus>取消</button><button class="primary" data-uninstall="${id}">${settings ? '打开应用设置' : '确认启动卸载'}</button></div>`
    modal.showModal()
  }
  function pendingDirs() {
    return (state.Analysis?.Unknown || []).filter(
      (p) => !state.Extra?.some((x) => x.Path === p),
    )
  }
  function leads() {
    const list = pendingDirs()
    return `<div class="pathline intro panel"><div><b>深度查找浏览器环境</b><small>扫描全部固定磁盘。匹配产品和环境特征的目录会自动加入本次清理范围。</small></div>
    <button data-analyze="all" class="outline">深度扫描</button></div>
    ${
      list.length
        ? `<details class="config panel"><summary>待核对的浏览器目录（${list.length}）</summary>
      <p class="note">这些目录有浏览器特征，归属尚未确定。请在原浏览器核实路径后再加入。</p>
      ${list.map((p, j) => (state.Extra?.some((x) => x.Path === p) ? '' : `<div class="pathline"><span class="path">${esc(p)}</span><div class="controls"><button data-assign="ads" data-id="${j}" class="link">加入 AdsPower</button><button data-assign="bit" data-id="${j}" class="link">加入比特</button></div></div>`)).join('')}</details>`
        : ''
    }`
  }

  function notify(msg) {
    const t = $('#toast')
    t.textContent = String(msg)
    t.hidden = false
    clearTimeout(feedback)
    feedback = setTimeout(() => (t.hidden = true), 5500)
  }
  let intent = null,
    confirmIDs = [],
    waiting = 0
  function quickClean(id, root = '') {
    const g = group(id)
    const list = cacheItems(id, root)
    if (!list.length) {
      notify('复查完成，没有可清理的缓存。')
      return
    }
    if (!g.Blocked) {
      confirmClean(list)
      return
    }
    const token = ++waiting
    modal.innerHTML = `<h2 id="modalTitle">请先退出 ${g.Title}</h2>
      <p>${esc(g.Blocked)}</p>
      <p>保存工作，${fingerprints.includes(id) ? '先关闭所有浏览器环境，再' : ''}在屏幕右下角点击「∧」，右键点击软件图标，选择「退出」。仅关闭窗口可能仍在后台运行。</p>
      <p class="note" id="checking">正在等待退出。净盘会自动复查并请你确认，不会强制关闭程序。</p>
      <div class="line actions"><button id="cancel" autofocus>取消等待</button></div>`
    modal.showModal()
    async function watch() {
      if (token !== waiting || !modal.open) return
      try {
        const result = await window.diskAction('__SESSION__', {
          Op: 'availability',
          Version: state.Version,
        })
        if (token !== waiting || !modal.open) return
        if (!result.BusyApps?.[id]) {
          modal.close()
          intent = { id, root }
          run('scan')
          return
        }
        $('#checking').textContent = result.BusyApps[id] + '。正在自动复查…'
        setTimeout(watch, 1800)
      } catch (e) {
        modal.close()
        notify(e)
      }
    }
    setTimeout(watch, 900)
  }
  modal.addEventListener('close', () => waiting++)
  setInterval(() => {
    if (
      state.Searching &&
      !busy() &&
      !pending &&
      !selected.size &&
      !modal.open &&
      !intent &&
      !document.activeElement.matches('input,select')
    )
      run('discovery')
  }, 1300)
  async function run(Op, data = {}) {
    if (pending) return
    pending = true
    clearTimeout(timer)
    try {
      const next = await window.diskAction('__SESSION__', {
        Op,
        Version: state.Version,
        ...data,
      })
      if (['open', 'locate', 'appfolder', 'system', 'uninstall'].includes(Op)) {
        if (Op === 'uninstall')
          notify('已请求打开卸载界面，操作完成后请刷新软件列表。')
        return
      }
      if (Op === 'discovery' && next.Searching) return
      if (Op === 'browse') {
        state.Page = next.Page
        tab = 'analysis'
        mode = 'tree'
        paint()
        $('main').scrollTop = 0
        return
      }
      if (Op === 'measure' || Op === 'analyze') {
        if (data.Kind === 'all') drive = ''
        mode = 'tree'
        tab = 'analysis'
      }
      if (Op === 'programs') tab = 'apps'
      if (next.Version !== state.Version) {
        $('#toast').hidden = true
        selected.clear()
        expanded.clear()
        limit = 80
        $('main').scrollTop = 0
      }
      const returning = state.Phase === 'elevating' && next.Phase === 'ready'
      state = next
      if (returning) notify(state.AccessNote)
      if (state.Phase === 'stopped') {
        intent = null
        notify('操作已停止')
      }
      paint()
      if (state.Phase === 'ready' && intent) {
        const { id, root } = intent
        intent = null
        quickClean(id, root)
      }
    } catch (e) {
      intent = null
      notify(e)
    } finally {
      pending = false
      if (busy()) timer = setTimeout(() => run('status'), 260)
    }
  }
  function check(id, list, label) {
    const valid = list.filter(enabled)
    const n = valid.filter((i) => selected.has(i.ID)).length
    return `<input type="checkbox" data-check="${id}" aria-label="${esc(label)}" ${valid.length ? '' : 'disabled'} ${n && n === valid.length ? 'checked' : ''} ${n && n < valid.length ? 'data-mixed' : ''}>`
  }
  function disks() {
    return (state.Report.Disks || [])
      .map((d) => {
        const space = items().filter((i) =>
          i.Path.toUpperCase().startsWith(d.Name),
        )
        const used = Math.max(0, d.Total - d.Free)
        const cache = Math.min(sum(space), used)
        const percent = (n) => (100 * n) / Math.max(1, d.Total)
        return `<div class="disk"><div class="diskHead">${icon('drive')}本地磁盘 (${esc(d.Name)})<small>共 ${bytes(d.Total)}</small></div>
    <div class="bar"><span class="used" style="width:${percent(used - cache)}%"></span><span class="reclaim" style="width:${percent(cache)}%"></span></div>
    <div class="legend"><span><i class="used"></i>其他已用 <b>${bytes(used - cache)}</b></span><span><i class="reclaim"></i>可清理 <b>${bytes(cache)}</b></span><span><i class="free"></i>可用空间 <b>${bytes(d.Free)}</b></span></div></div>`
      })
      .join('')
  }
  function openFolder(i) {
    return `<button class="more" title="打开文件夹" aria-label="打开 ${esc(i.Path)}" data-open="${i.ID}">${icon('folder')}</button>`
  }
  function rootLines(g, automatic = false) {
    const roots = ofKind(g.ID).filter(
      (i) =>
        !i.Profile &&
        (!automatic || !state.Extra?.some((s) => s.Path === i.Path)),
    )
    return (
      roots
        .map(
          (i) =>
            `<div class="pathline"><span class="path">${state.Discovered?.some((d) => d.Path === i.Path) ? '深度发现 · ' : ''}${esc(i.Single || i.Path)}</span>${openFolder(i)}</div>`,
        )
        .join('') || '<p class="dim">未找到默认目录</p>'
    )
  }
  function summaryRow(g) {
    const list = ofKind(g.ID),
      found = list.length,
      fp = ['ads', 'bit'].includes(g.ID)
    const count = list.filter((i) => i.Profile).length
    const hint = !found
      ? g.Skipped
        ? '目录不可访问，展开查看详情'
        : fp
          ? state.Searching
            ? '正在自动查找环境…'
            : '未发现可识别的本地环境'
          : '未检测到目录'
      : (fp ? count + ' 个环境 · ' : '') + (g.Blocked ? '需先退出软件' : g.Hint)
    const show = expanded.has(g.ID)
    return `<div class="row">
    ${check(g.ID, list, '选择' + g.Title)}
    <div class="name">${icon(actionIcons[g.ID] || g.ID)}<div><b>${g.Title}</b><small class="${found && g.Blocked ? 'warn' : ''}">${esc(hint)}</small></div>${clientKinds.includes(g.ID) ? cacheAction(g) : ''}</div>
    <span class="num optional">${found ? bytes(g.Total) : '—'}</span>
    <span class="num ${g.Bytes ? 'cache' : 'dim'}">${found ? bytes(g.Bytes) : '—'}</span>
    <button class="more" data-more="${g.ID}" aria-label="${g.Title}详情" aria-expanded="${show}">${icon(show ? 'up' : 'down')}</button>
  </div>${
    show
      ? `<div class="details">
    <p>${g.Hint} · 匹配 ${amt(g.Files)} 个文件${g.Skipped ? ' · 跳过 ' + amt(g.Skipped) + ' 项' : ''}</p>
    ${fp ? `<p>保留 ${bytes(g.Total - g.Bytes)} · 含识别出的内核 ${bytes(g.Kernels)}、备份 ${bytes(g.Backups)}</p>` : ''}
    ${rootLines(g)}
    ${fp ? '<button class="link" data-rank="' + g.ID + '">查看环境排行</button><button class="link" data-analyze="all">重新深扫</button>' : ''}
  </div>`
      : ''
  }`
  }
  function home() {
    const chart = disks()
    return `<div class="tools"><div class="line"><h1>空间清理</h1>${state.Admin ? '<span class="accessMode">管理员模式</span>' : '<span class="accessMode basic">普通模式</span>'}</div><div class="controls"><button class="link" data-analyze="appdata">分析 AppData</button>
    <button class="outline" data-analyze="all">${icon('drive')}全盘分析与浏览器深扫</button></div></div>
   ${chart ? '<div class="panel disks">' + chart + '</div>' : ''}
  ${advice()}<div class="tools"><div><h2>常规清理</h2><small>批量可选 ${bytes(sum(regularItems().filter(enabled)))}</small><button class="link" data-tab="windows">深度清理 ${bytes(sum(groups().filter((g) => deepKinds.includes(g.ID))))}</button></div><button class="link" data-tab="paths">${icon('folder')}管理扫描目录</button></div>
  <div class="panel"><div class="row head">${check('all', regularItems(), '全选常规项目，Telegram 除外')}<span>项目</span><span class="num optional">目录占用</span><span class="num">可清理</span></div>
  ${groups()
    .filter((g) => !deepKinds.includes(g.ID))
    .sort((a, b) => b.Bytes - a.Bytes || b.Total - a.Total)
    .map(summaryRow)
    .join('')}</div>
  <p class="note">按文件大小估算。已跳过 ${amt(sum(groups(), 'Links'))} 个链接。点击「退出指引」可自动等待软件关闭并复扫。</p>`
  }
  function ranking() {
    return items()
      .filter(
        (i) =>
          i.Profile &&
          ['ads', 'bit'].includes(i.Kind) &&
          (!kind || i.Kind === kind) &&
          i.Path.toLowerCase().includes(search.trim().toLowerCase()),
      )
      .sort((a, b) => b[sort] - a[sort])
  }
  function rankRows() {
    const list = ranking()
    if (!list.length)
      return `<div class="empty panel"><h2>${search || kind ? '没有匹配的环境' : '未识别到浏览器环境'}</h2><p class="dim">${state.Searching ? '正在自动查找其他磁盘上的环境。' : '可以重新检查本地固定磁盘，无法确定归属的目录会自动保留。'}</p><button class="outline" data-analyze="all">重新深扫</button></div>`
    const max = list.reduce((n, i) => Math.max(n, i.Total), 1)
    return `<div class="panel"><div class="row rank head">${check('rank', list, '选择全部匹配环境的缓存')}<span>环境目录 · ${amt(list.length)} 个</span><span class="num">总占用</span><span class="num">可清缓存</span></div>
  ${list
    .slice(0, limit)
    .map((i) => {
      const g = group(i.Kind)
      const parts = i.Path.split(/[\\/]/)
      const name = /^(Default|Profile \d+)$/i.test(parts.at(-1))
        ? parts.slice(-2).join(' / ')
        : parts.at(-1)
      return `<div class="row rank">${check(i.ID, [i], '选择 ' + name + ' 的缓存')}
    <div class="name"><b>${g.Title} · ${esc(name)}</b><small>${esc(i.Path)}</small>${g.Blocked ? '<small class="warn">' + esc(g.Blocked) + '</small>' : ''}</div>
    <div class="num">${bytes(i.Total)}<span class="meter"><i style="width:${(100 * i.Total) / max}%"></i></span></div>
    <span class="num cache">${bytes(i.Bytes)}</span>${openFolder(i)}</div>`
    })
    .join(
      '',
    )}</div>${list.length > limit ? '<button class="link" id="load">显示更多</button>' : ''}`
  }
  function rank() {
    return `<div class="tools"><h1>环境排行</h1><div class="controls">
  <select id="kind" aria-label="浏览器"><option value="">全部浏览器</option><option value="ads">AdsPower</option><option value="bit">比特指纹浏览器</option></select>
  <input id="search" type="search" placeholder="搜索环境目录" aria-label="搜索环境目录" value="${esc(search)}">
  <select id="sort" aria-label="排序"><option value="Total">总占用从大到小</option><option value="Bytes">可清缓存从大到小</option></select></div></div>
  <p class="note">按本地目录识别环境。勾选后只清缓存。移除整个环境前，请在对应浏览器中核对目录和环境 ID。</p>
  <div id="ranks">${rankRows()}</div>`
  }
  function directories() {
    return `<h1>扫描目录</h1><p class="note">自动查找当前用户的常用路径。会自动匹配本地磁盘上的指纹浏览器环境。下方可选填自定义路径。</p>${leads()}
  ${['ads', 'bit']
    .map((id) => {
      const g = group(id)
      return `<section class="config panel"><h2>${g.Title}</h2>
    <small>${id === 'ads' ? '在「设置 → 本地设置 → 缓存设置」查看缓存目录。' : '在「系统设置 → 基础设置 → 浏览器缓存」查看目录。'}</small>
    <form class="controls" data-add="${id}"><input required aria-label="${g.Title}缓存目录" placeholder="粘贴完整路径，如 D:\\${id === 'ads' ? 'AdsPower' : 'BitBrowser'}\\Cache"><button class="outline">添加并扫描</button></form>
    ${rootLines(g, true)}
    ${(state.Extra || [])
      .map((x, j) =>
        x.Kind === id
          ? `<div class="pathline"><span class="path">手动添加 · ${esc(x.Path)}</span>${ofKind(
              id,
            )
              .filter((i) => !i.Profile && i.Path === x.Path)
              .map(openFolder)
              .join(
                '',
              )}<button class="link" data-remove="${j}">移出扫描范围</button></div>`
          : '',
      )
      .join('')}
    </section>`
    })
    .join(
      '',
    )}<p class="note">移出扫描范围不会删除磁盘文件。重新扫描会重置勾选。</p>`
  }
  function diskChanges() {
    const before = state.Result?.Before || []
    return (state.Report?.Disks || [])
      .map((d) => {
        const old = before.find((x) => x.Name === d.Name)
        if (!old) return ''
        const diff = d.Free - old.Free
        return `<p>${esc(d.Name)} 可用空间 ${bytes(old.Free)} → ${bytes(d.Free)} （${diff >= 0 ? '+' : '−'}${bytes(Math.abs(diff))}）</p>`
      })
      .join('')
  }
  function retryAccess() {
    return '<button class="outline retry" data-elevate>申请管理员权限并重扫</button>'
  }
  function askAccess() {
    modal.innerHTML = `<h2 id="modalTitle">申请管理员权限并重新扫描？</h2>
      <p>请在 Windows 授权窗口选择「是」。授权成功后将重新打开净盘并扫描常用目录，不会自动删除文件。</p>
      <p class="note">重新启动会清空勾选、手动路径和分析结果。选择「否」将保留当前结果，继续使用普通模式。</p>
      <div class="line actions"><button id="cancel" autofocus>取消</button><button class="primary" id="grant">继续授权</button></div>`
    modal.showModal()
  }
  function scanNotice(report) {
    if (!report) return ''
    const reasons = [
      ['Denied', state.Admin ? '访问受限' : '权限不足'],
      ['Locked', '文件正在使用'],
      ['Missing', '文件已移动或删除'],
      ['Other', '其他原因'],
    ]
    const total = reasons.reduce((n, [key]) => n + (report[key] || 0), 0)
    const counts = reasons
      .filter(([k]) => report[k])
      .map(([k, name]) => name + ' ' + amt(report[k]) + ' 项')
      .join(' · ')
    const examples = (paths, total, label) =>
      paths?.length
        ? `<details><summary>${label}（${paths.length < total ? '前 ' : ''}${paths.length} 项）</summary><div class="sampleList">${paths.map((x) => '<p class="path">' + esc(x) + '</p>').join('')}</div></details>`
        : ''
    const system = report.SystemDenied
      ? `<div class="systemSkip"><b>已跳过 ${amt(report.SystemDenied)} 项受限的系统数据</b><p>Windows 限制访问这些位置，管理员也可能无法读取。占用未计入统计，无需处理。</p>${examples(report.SystemPaths, report.SystemDenied, '查看系统路径')}</div>`
      : ''
    const help = report.Denied
      ? state.Admin
        ? '管理员模式已生效。以下项目未完全计入统计，无需重复授权。'
        : (state.AccessNote ? state.AccessNote + '。' : '') +
          '可继续清理已扫描的文件，或授权后重新扫描。'
      : '已保留这些项目，统计结果可能偏小。'
    if (!total) return system
    const summary =
      report.Denied === total
        ? state.Admin
          ? `${system ? '另有 ' : ''}${amt(total)} 项访问受限`
          : `权限不足，扫描跳过 ${amt(total)} 项`
        : `扫描跳过 ${amt(total)} 项 · ${counts}`
    return (
      system +
      `<div class="notice warn scanNotice"><div class="pathline"><div><b>${summary}</b><p>${help}</p></div>
    ${report.Denied && !state.Admin ? retryAccess() : ''}</div>
    ${examples(report.Warnings, total, '查看原因')}</div>`
    )
  }
  function message() {
    const r = state.Result
    const normal =
      tab === 'home' && state.Report && !state.Admin && !state.Report.Denied
    const details = (list) =>
      `<details><summary>查看原因</summary>${list.map((s) => '<p>' + esc(s) + '</p>').join('')}</details>`
    return (
      (r
        ? `<div role="status" class="notice">${r.Stopped ? '清理已停止' : '清理结束'}，已删除 ${amt(r.Files)} 个文件，合计 ${bytes(r.Bytes)}。${r.Skipped ? '跳过 ' + amt(r.Skipped) + ' 个文件。' : ''}${r.Denied ? '其中 ' + amt(r.Denied) + ' 项权限不足。' : ''}${diskChanges()}${r.Issues?.length ? details(r.Issues) : ''}</div>`
        : '') +
      scanNotice(state.Report) +
      (normal
        ? `<div class="notice pathline standard"><span>${esc(state.AccessNote || '当前使用普通模式，可继续扫描和清理。')}</span>${retryAccess()}</div>`
        : '')
    )
  }
  function finish() {
    const list = checked()
    bottom.innerHTML = `<div><div class="size">预计释放 <strong>${bytes(sum(list))}</strong><span class="dim">· ${amt(sum(list, 'Files'))} 个文件</span></div>
  <div class="hint">保留账号、聊天记录、浏览器环境和登录数据</div></div>
  <div class="line">${list.length ? '<button id="reset" class="link">清空选择</button>' : ''}<button class="primary" id="clean" ${list.length ? '' : 'disabled'}>${icon('clean')}清理所选</button></div>`
  }
  function paint() {
    document.querySelectorAll('nav button').forEach((b) => {
      b.setAttribute('aria-current', String(tab === b.dataset.tab))
      b.disabled = busy()
    })
    const elevating = state.Phase === 'elevating'
    $('#refresh').disabled = elevating
    if (elevating) {
      $('#refresh').textContent = '等待授权'
      content.innerHTML =
        '<section class="work"><h1>正在申请管理员权限</h1><div class="track"></div><p>请在 Windows 弹窗中选择。拒绝授权将返回普通模式。</p></section>'
      bottom.innerHTML =
        '<span class="dim">授权只会重新扫描，不会自动删除文件</span>'
      return
    }
    $('#refresh').innerHTML = busy()
      ? '停止'
      : icon('refresh') +
        (tab === 'apps'
          ? '刷新软件'
          : tab === 'analysis'
            ? '重新分析'
            : '重新扫描')
    if (busy()) {
      const label = {
        scan: '正在扫描磁盘',
        clean: '正在清理所选文件',
        rescan: '正在复测磁盘空间',
        programs: '正在读取已安装软件',
        analyze: '正在分析空间并查找浏览器环境',
        measure: '正在统计安装目录',
        matching: '正在核对浏览器与系统缓存',
      }[state.Phase]
      if ($('.work') && $('.work h1').textContent === label) {
        $('.work p').textContent =
          state.Label + ' · ' + amt(state.Count) + ' 个文件'
        return
      }
      content.innerHTML = `<section class="work"><h1>${label}</h1><div class="track"></div><p>${esc(state.Label)} · ${amt(state.Count)} 个文件</p>${message()}</section>`
      bottom.innerHTML = '<span class="dim">所有操作仅在本机执行</span>'
      return
    }
    content.innerHTML =
      (tab === 'home' || tab === 'windows' || tab === 'rank' ? message() : '') +
      (state.Report
        ? {
            home,
            rank,
            paths: directories,
            analysis: analysisView,
            windows: windowsView,
            apps: softwareView,
          }[tab]()
        : '<div class="empty"><h1>扫描已停止</h1><p>请重新扫描以查看完整结果。</p><button id="restart" class="primary">重新扫描</button></div>')
    if ($('#kind')) {
      $('#kind').value = kind
      $('#sort').value = sort
    }
    document
      .querySelectorAll('[data-mixed]')
      .forEach((el) => (el.indeterminate = true))
    if (['analysis', 'apps', 'paths'].includes(tab)) {
      bottom.innerHTML =
        tab === 'apps'
          ? '<span class="dim">已保护指纹浏览器、微信、QQ 和 Telegram，避免误卸载。</span><button class="outline" data-tab="analysis">全盘分析</button>'
          : '<span class="dim">分析不会删除文件。清理前可核对目录与大小。</span><button class="outline" data-tab="home">返回空间清理</button>'
    } else finish()
  }
  function confirmClean(list = checked()) {
    confirmIDs = list.map((i) => i.ID)
    const version = state.Version
    if (!list.length) return
    modal.innerHTML = `<h2 id="modalTitle">确认清理 ${bytes(sum(list))}？</h2>
  <p>将永久删除以下 ${amt(sum(list, 'Files'))} 个文件，不经过回收站。请先退出相关程序。</p>
  ${groups()
    .map((g) => {
      const matches = list.filter((i) => i.Kind === g.ID)
      const count = matches.filter((i) => i.Profile).length
      return matches.length
        ? `<div class="line"><span>${g.Title}${count ? ' · ' + count + ' 个环境' : ''}</span><b>${bytes(sum(matches))}</b></div>`
        : ''
    })
    .join('')}
  <details class="review"><summary>核对所选目录（${list.length}）</summary>${list.map((i) => `<p class="path">${esc(i.Single || i.Path)} · ${bytes(i.Bytes)}</p>`).join('')}</details>
  ${list.some((i) => i.Kind === 'telegram') ? '<p class="notice warn">Telegram 图片和视频缓存将从本机移除。请先另存重要媒体，原消息失效时可能无法重新下载。</p>' : ''}
  <p class="note">保留账号、登录数据、聊天记录和浏览器环境。实际可用空间以复测为准。</p>
  <div class="line actions"><button id="cancel" autofocus>取消</button><button class="primary" id="confirm" data-version="${version}">确认删除</button></div>`
    modal.showModal()
  }
  document.addEventListener('click', (e) => {
    const b = e.target.closest('button')
    if (pending || !b || b.disabled || b.closest('form')) return
    const a = b.dataset
    if (a.elevate !== undefined) askAccess()
    else if (b.id === 'grant') {
      modal.close()
      run('elevate', { Confirm: true })
    } else if (a.cache) quickClean(a.cache, a.root)
    else if (b.id === 'recommend') confirmClean(recommended())
    else if (a.analyze)
      run('analyze', {
        Kind: a.analyze,
        Path: a.analyze === 'drive' ? drive : '',
      })
    else if (a.node !== undefined)
      run('browse', { Index: +a.node, Offset: +a.offset || 0 })
    else if (a.locate !== undefined) run('locate', { Index: +a.locate })
    else if (a.mode) {
      mode = a.mode
      paint()
    } else if (a.system) run('system', { Kind: a.system })
    else if (a.appfolder !== undefined)
      run('appfolder', { Index: +a.appfolder })
    else if (a.measure !== undefined) {
      const node = state.Catalog.Folders?.[a.measure]
      if (node != null) run('browse', { Index: node })
      else run('measure', { Index: +a.measure })
    } else if (a.removeapp !== undefined) askUninstall(+a.removeapp)
    else if (a.uninstall !== undefined) {
      modal.close()
      run('uninstall', { Index: +a.uninstall, Confirm: true })
    } else if (a.assign) {
      run('add', { Kind: a.assign, Path: pendingDirs()[+a.id] })
    } else if (a.tab || a.rank) {
      if (a.tab === 'apps' && !state.Catalog) {
        run('programs')
        return
      }
      if (
        tab !== a.tab &&
        (!['home', 'rank'].includes(tab) ||
          !['home', 'rank'].includes(a.tab || 'rank'))
      )
        selected.clear()
      if (a.rank) {
        kind = a.rank
        search = ''
        sort = 'Total'
      }
      tab = a.tab || 'rank'
      $('main').scrollTop = 0
      paint()
    } else if (a.more) {
      if (expanded.has(a.more)) expanded.delete(a.more)
      else expanded.add(a.more)
      paint()
      $('[data-more="' + a.more + '"]').focus({ preventScroll: true })
    } else if (a.open) run('open', { Index: +a.open })
    else if (a.remove) run('remove', { Index: +a.remove })
    else
      switch (b.id) {
        case 'moreapps':
          appLimit += 60
          paint()
          break
        case 'refresh':
          if (!busy() && tab === 'apps') {
            run('programs')
            break
          }
          if (!busy() && tab === 'analysis') {
            if (state.Analysis?.Roots?.[0]?.Path === state.AppData)
              run('analyze', { Kind: 'appdata' })
            else run('analyze', { Kind: 'drive', Path: drive })
            break
          }
        case 'restart':
          run(busy() ? 'stop' : 'scan')
          break
        case 'clean':
          confirmClean()
          break
        case 'reset':
          selected.clear()
          paint()
          break
        case 'cancel':
          modal.close()
          break
        case 'confirm':
          modal.close()
          if (+a.version !== state.Version) {
            notify('清理范围已更新，请重新确认。')
            break
          }
          if (tab === 'apps' || tab === 'analysis') tab = 'home'
          run('clean', { Confirm: true, IDs: confirmIDs })
          break
        case 'load':
          limit += 80
          paint()
          break
      }
  })
  document.addEventListener('submit', (e) => {
    e.preventDefault()
    run('add', {
      Kind: e.target.dataset.add,
      Path: e.target.querySelector('input').value,
    })
  })
  document.addEventListener('change', (e) => {
    const el = e.target,
      id = el.dataset.check
    if (el.id === 'drive') {
      drive = el.value
      return
    }
    if (el.id === 'threshold') {
      threshold = +el.value
      paint()
      return
    }
    if (el.id === 'apporder') {
      appOrder = el.value
      appLimit = 60
      paint()
      return
    }
    if (id) {
      const list =
        id === 'rank'
          ? ranking()
          : id === 'all'
            ? regularItems()
            : group(id)
              ? ofKind(id)
              : items().filter((i) => i.ID === +id)
      for (const i of list.filter(enabled)) {
        if (el.checked) selected.add(i.ID)
        else selected.delete(i.ID)
      }
      paint()
      $('[data-check="' + id + '"]')?.focus({ preventScroll: true })
    } else if (el.id === 'kind' || el.id === 'sort') {
      if (el.id === 'kind') kind = el.value
      else sort = el.value
      limit = 80
      paint()
      $('#' + el.id).focus()
    }
  })
  document.addEventListener('input', (e) => {
    if (e.target.id === 'appsearch') {
      appFilter = e.target.value
      appLimit = 60
      $('#programlist').innerHTML = programsList()
    }
    if (e.target.id === 'search') {
      search = e.target.value
      limit = 80
      $('#ranks').innerHTML = rankRows()
      document
        .querySelectorAll('[data-mixed]')
        .forEach((el) => (el.indeterminate = true))
    }
  })
  for (const event of ['dragover', 'drop'])
    window.addEventListener(event, (e) => e.preventDefault())
  document.addEventListener('keydown', (e) => {
    if (e.key === 'F5' || (e.ctrlKey && e.key.toLowerCase() === 'r'))
      e.preventDefault()
  })
  if (typeof window.diskAction === 'function') run('scan')
  else window.addEventListener('load', () => run('scan'), { once: true })
})()

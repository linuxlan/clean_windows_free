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
  const busy = () => ['scan', 'clean', 'rescan'].includes(state.Phase)
  function notify(msg) {
    const t = $('#toast')
    t.textContent = String(msg)
    t.hidden = false
    clearTimeout(feedback)
    feedback = setTimeout(() => (t.hidden = true), 5500)
  }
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
      if (Op === 'open') return
      if (next.Version !== state.Version) {
        selected.clear()
        expanded.clear()
        limit = 80
        $('main').scrollTop = 0
      }
      state = next
      paint()
    } catch (e) {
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
            `<div class="pathline"><span class="path">${esc(i.Path)}</span>${openFolder(i)}</div>`,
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
      ? fp
        ? '未检测到目录，可手动添加'
        : '未检测到目录'
      : g.Blocked || (fp ? count + ' 个环境 · ' : '') + g.Hint
    const show = expanded.has(g.ID)
    return `<div class="row">
    ${check(g.ID, list, '选择' + g.Title)}
    <div class="name">${icon(g.ID)}<div><b>${g.Title}</b><small class="${found && g.Blocked ? 'warn' : ''}">${esc(hint)}</small></div></div>
    <span class="num optional">${found ? bytes(g.Total) : '—'}</span>
    <span class="num ${g.Bytes ? 'cache' : 'dim'}">${found ? bytes(g.Bytes) : '—'}</span>
    <button class="more" data-more="${g.ID}" aria-label="${g.Title}详情" aria-expanded="${show}">${icon(show ? 'up' : 'down')}</button>
  </div>${
    show
      ? `<div class="details">
    <p>${g.Hint} · 匹配 ${amt(g.Files)} 个文件${g.Skipped ? ' · 跳过 ' + amt(g.Skipped) + ' 项' : ''}</p>
    ${rootLines(g)}
    ${fp ? '<button class="link" data-rank="' + g.ID + '">查看环境排行</button><button class="link" data-tab="paths">添加目录</button>' : ''}
  </div>`
      : ''
  }`
  }
  function home() {
    const chart = disks()
    return `${chart ? '<div class="panel disks">' + chart + '</div>' : ''}
  <div class="tools"><div><h1>清理项目</h1><small>共匹配 ${bytes(sum(groups()))}</small></div><button class="link" data-tab="paths">${icon('folder')}管理扫描目录</button></div>
  <div class="panel"><div class="row head">${check('all', items(), '全选可清理项目')}<span>项目</span><span class="num optional">目录占用</span><span class="num">可清理</span></div>
  ${groups().map(summaryRow).join('')}</div>
  <p class="note">按文件大小估算。关闭正在运行的浏览器并重新扫描后，可选择相应缓存。</p>`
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
      return `<div class="empty panel"><h2>${search || kind ? '没有匹配的环境' : '未识别到浏览器环境'}</h2><p class="dim">请核对筛选条件和浏览器的缓存路径。</p><button class="outline" data-tab="paths">查看扫描目录</button></div>`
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
    return `<h1>扫描目录</h1><p class="note">自动查找当前用户的常用路径。若浏览器缓存已迁移，请添加新的专用目录，本次运行有效。</p>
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
  function message() {
    const r = state.Result
    const skipped = sum(groups(), 'Skipped')
    const warnings = state.Report?.Warnings || []
    const details = (list) =>
      `<details><summary>查看原因</summary>${list.map((s) => '<p>' + esc(s) + '</p>').join('')}</details>`
    return (
      (r
        ? `<div role="status" class="notice">${r.Stopped ? '清理已停止' : '清理结束'}，已删除 ${amt(r.Files)} 个文件，合计 ${bytes(r.Bytes)}。${r.Skipped ? '跳过 ' + amt(r.Skipped) + ' 个文件。' : ''}${diskChanges()}${r.Issues?.length ? details(r.Issues) : ''}</div>`
        : '') +
      (skipped
        ? `<div class="notice warn">扫描已跳过 ${amt(skipped)} 个链接或无法访问的项目。${warnings.length ? details(warnings) : ''}</div>`
        : '')
    )
  }
  function finish() {
    const list = checked()
    bottom.innerHTML = `<div><div class="size">预计释放 <strong>${bytes(sum(list))}</strong><span class="dim">· ${amt(sum(list, 'Files'))} 个文件</span></div>
  <div class="hint">保留浏览器环境、Cookie、扩展和站点数据</div></div>
  <div class="line">${list.length ? '<button id="reset" class="link">清空选择</button>' : ''}<button class="primary" id="clean" ${list.length ? '' : 'disabled'}>${icon('clean')}清理所选</button></div>`
  }
  function paint() {
    document.querySelectorAll('nav button').forEach((b) => {
      b.setAttribute('aria-current', String(tab === b.dataset.tab))
      b.disabled = busy()
    })
    $('#refresh').innerHTML = busy() ? '停止' : icon('refresh') + '重新扫描'
    if (busy()) {
      const label = {
        scan: '正在扫描磁盘',
        clean: '正在清理所选文件',
        rescan: '正在复测磁盘空间',
      }[state.Phase]
      content.innerHTML = `<section class="work"><h1>${label}</h1><div class="track"></div><p>${esc(state.Label)} · ${amt(state.Count)} 个文件</p>${message()}</section>`
      bottom.innerHTML = '<span class="dim">所有操作仅在本机执行</span>'
      return
    }
    content.innerHTML =
      message() +
      (state.Report
        ? { home, rank, paths: directories }[tab]()
        : '<div class="empty"><h1>扫描已停止</h1><p>请重新扫描以查看完整结果。</p><button id="restart" class="primary">重新扫描</button></div>')
    if ($('#kind')) {
      $('#kind').value = kind
      $('#sort').value = sort
    }
    document
      .querySelectorAll('[data-mixed]')
      .forEach((el) => (el.indeterminate = true))
    finish()
  }
  function confirmClean() {
    const list = checked()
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
  <details class="review"><summary>核对所选目录（${list.length}）</summary>${list.map((i) => `<p class="path">${esc(i.Path)} · ${bytes(i.Bytes)}</p>`).join('')}</details>
  <p class="note">缓存会随使用重新生成。清理不会移除浏览器环境。实际可用空间以复测为准。</p>
  <div class="line actions"><button id="cancel" autofocus>取消</button><button class="primary" id="confirm">确认删除</button></div>`
    modal.showModal()
  }
  document.addEventListener('click', (e) => {
    const b = e.target.closest('button')
    if (!b || b.disabled || b.closest('form')) return
    const a = b.dataset
    if (a.tab || a.rank) {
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
        case 'refresh':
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
          run('clean', { Confirm: true, IDs: [...selected] })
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
    if (id) {
      const list =
        id === 'rank'
          ? ranking()
          : id === 'all'
            ? items()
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

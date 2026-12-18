from pathlib import Path
from playwright.sync_api import sync_playwright
import json, subprocess, os, tempfile

work = tempfile.TemporaryDirectory()
tmp = Path(work.name)
subprocess.run(["go", "test", "-c", "-o", str(tmp / "bridge")], check=True)
html = (
    Path("ui/index.html")
    .read_text()
    .replace("/*STYLE*/", Path("ui/app.css").read_text())
    .replace("/*SCRIPT*/", Path("ui/app.js").read_text())
)
p = subprocess.Popen(
    [str(tmp / "bridge"), "-test.run", "^TestUIBridge$"],
    text=True,
    stdin=subprocess.PIPE,
    stdout=subprocess.PIPE,
    env=dict(os.environ, JINGPAN_UI_TEST="1"),
)


def send(key, q):
    p.stdin.write(json.dumps(q) + "\n")
    p.stdin.flush()
    line = p.stdout.readline()
    return json.loads(line)


with sync_playwright() as driver:
    browser = driver.chromium.launch(channel="chrome", headless=True)
    page = browser.new_page(viewport=dict(width=1060, height=804))
    page.set_default_timeout(4500)
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.expose_function("diskAction", send)
    page.set_content(html)

    def click(s):
        page.locator(s).first.click()

    def snap(n):
        if "UI_CAPTURES" in os.environ:
            page.screenshot(path=Path(os.environ["UI_CAPTURES"]) / (n + ".png"))
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")

    page.wait_for_selector("[data-check=ads]")
    page.locator(".row:has([data-check=ads])").get_by_text("3 个环境").wait_for()
    assert "普通模式" in page.locator(".accessMode").inner_text()
    assert "权限不足，扫描跳过 372 项" in page.locator(".scanNotice").inner_text()
    click(".scanNotice summary")
    assert page.locator(".scanNotice details p").count() == 64
    assert "Access is denied" not in page.locator(".scanNotice").inner_text()
    click(".scanNotice summary")
    snap("denied")
    page.set_viewport_size(dict(width=634, height=460))
    snap("denied-small")
    page.set_viewport_size(dict(width=1060, height=804))
    click("[data-check=bit]")
    click("[data-elevate]")
    assert "不会自动删除" in page.locator("dialog").inner_text()
    click("#grant")
    page.get_by_text("已取消授权", exact=False).first.wait_for()
    assert page.locator("[data-check=bit]").is_checked()
    click("#reset")
    click("#refresh")
    page.wait_for_selector(".accessMode")
    assert "管理员模式" in page.locator(".accessMode").inner_text()
    assert page.locator("[data-elevate]").count() == 0
    click("#recommend")
    summary = page.locator("dialog").inner_text()
    assert "Telegram" not in summary and "QQ" not in summary and "微信" in summary
    click("#cancel")
    click("[data-cache=telegram]")
    assert "无法重新下载" in page.locator("dialog").inner_text()
    snap("telegram")
    click("#cancel")
    click("[data-check=ads]")
    snap("home")
    click("nav [data-tab=rank]")
    snap("rank")
    page.fill("#search", "01fd")
    assert page.locator(".row.rank:not(.head)").count() == 1
    click("#reset")
    click("[data-check=rank]")
    click("#clean")
    snap("dialog")
    click("dialog summary")
    assert "01fd132a" in page.locator("dialog .path").inner_text()
    click("#cancel")
    assert not page.locator("dialog").is_visible()
    click("#clean")
    click("#confirm")
    page.wait_for_selector(".notice")
    page.wait_for_selector(".row.rank:not(.head)")
    assert "375 MB" in page.locator(".notice").first.inner_text()
    assert page.locator(".row.rank:not(.head) .cache").inner_text() == "0 B"
    click("[data-open]")
    click("nav [data-tab=paths]")
    page.fill("[data-add=bit] input", r"D:\BitCache")
    click("[data-add=bit] button")
    page.wait_for_selector("[data-remove]")
    snap("paths")
    click("[data-remove]")
    page.wait_for_selector("[data-add=ads]")
    assert page.locator("[data-remove]").count() == 0
    click("nav [data-tab=home]")
    page.set_viewport_size(dict(width=634, height=460))
    click("[data-check=all]")
    assert not page.locator("[data-check=telegram]").is_checked()
    snap("small")
    click("[data-more=ads]")
    assert page.locator(".details").count() == 1
    click("nav [data-tab=analysis]")
    snap("small-analysis")
    page.set_viewport_size(dict(width=1060, height=804))
    click("[data-analyze=appdata]")
    page.wait_for_selector(".foldertitle")
    assert "AppData" in page.locator(".foldertitle").inner_text()
    assert page.locator(".usage .entry").count() == 3
    snap("appdata")
    click(".scoped [data-cache=ads]")
    assert "1.1 GB" in page.locator("dialog").inner_text()
    assert "Apps/AdsPower Cache" not in page.locator("dialog").text_content()
    click("#cancel")
    click(".usage .entry")
    page.wait_for_selector(".foldertitle button.outline")
    snap("local")
    click(".foldertitle button.outline")
    click("[data-analyze=drive]")
    page.wait_for_selector(".foldertitle")
    assert "自动匹配 1 个指纹" in page.locator(".notice:not(.warn)").inner_text()
    assert "权限不足" not in page.locator("main").inner_text()
    assert page.locator("[data-elevate]").count() == 0
    assert "8 项" in page.locator(".systemSkip").inner_text()
    assert "9 项访问受限" in page.locator(".scanNotice").inner_text()
    click(".systemSkip summary")
    click(".scanNotice summary")
    assert page.locator(".systemSkip details p").count() == 8
    assert page.locator(".scanNotice details p").count() == 9
    snap("restricted")
    click(".systemSkip summary")
    click(".scanNotice summary")
    assert "未知" in page.locator(".usage").filter(has_text="SystemData").inner_text()
    snap("analysis")
    click("[data-mode=large]")
    page.select_option("#threshold", "1024")
    assert "video.mp4" in page.locator("main").inner_text()
    snap("large")
    click("[data-mode=focus]")
    assert "Telegram" in page.locator("main").inner_text()
    click("nav [data-tab=windows]")
    click("[data-check=kernel]")
    snap("windows")
    click("#clean")
    assert "633 MB" in page.locator("dialog").inner_text()
    click("#cancel")
    click("nav [data-tab=apps]")
    page.wait_for_selector(".program")
    assert page.locator(".program").count() == 9
    portable = page.locator(".program:has([data-cache=bit])")
    assert "仅数据" in portable.inner_text() and "2 个环境" in portable.inner_text()
    assert portable.locator("[data-removeapp]").count() == 0
    assert page.locator(".program [data-removeapp]").count() == 2
    page.select_option("#apporder", "measured")
    assert "目录实测" in page.locator(".program").first.inner_text()
    snap("apps")
    click(".program [data-rank=ads]")
    assert page.locator(".row.rank:not(.head)").count() == 3
    click("nav [data-tab=apps]")
    click(".program [data-cache=wechat]")
    assert "843 MB" in page.locator("dialog").inner_text()
    click("#confirm")
    page.wait_for_selector(".notice")
    assert "843 MB" in page.locator(".notice").first.inner_text()
    assert page.locator("[data-cache=wechat]").count() == 0
    click("[data-cache=qq]")
    page.wait_for_selector("#checking")
    snap("exit")
    page.wait_for_selector("dialog #confirm")
    assert "821 MB" in page.locator("dialog").inner_text()
    click("#cancel")
    click("nav [data-tab=apps]")
    page.fill("#appsearch", "Studio")
    assert page.locator(".program").count() == 1
    click("[data-removeapp]")
    snap("uninstall")
    click("#cancel")
    click("[data-measure]")
    page.wait_for_selector(".foldertitle")
    assert "980 MB" in page.locator(".foldertitle").inner_text()
    print("UI smoke OK", errors)
    assert not errors
    browser.close()
p.stdin.close()
assert p.wait() == 0

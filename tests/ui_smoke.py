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
    snap("small")
    click("[data-more=ads]")
    assert page.locator(".details").count() == 1
    print("UI smoke OK", errors)
    assert not errors
    browser.close()
p.stdin.close()
assert p.wait() == 0

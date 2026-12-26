#!/usr/bin/env python3
"""Layout and offline preview smoke checks for heyagent."""

from __future__ import annotations

import functools
import http.server
import os
import sys
import threading
from pathlib import Path

from playwright.sync_api import Page, sync_playwright

ROOT = Path(__file__).resolve().parent.parent
DEFAULT_CHROME_BIN = str(
    Path.home()
    / "Library/Caches/ms-playwright"
    / "chromium_headless_shell-1254/chrome-headless-shell-mac-arm64/chrome-headless-shell"
)


def launch_browser(pw):
    exe = os.environ.get("PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH")
    if not exe and Path(DEFAULT_CHROME_BIN).exists():
        exe = DEFAULT_CHROME_BIN
    kwargs = {"executable_path": exe} if exe else {}
    return pw.chromium.launch(**kwargs)


def open_app(
    browser,
    base_url: str,
    *,
    width: int,
    height: int,
    page_errors: list[str] | None = None,
) -> Page:
    """앱을 열고, 같은 출처 리소스(CSS·JS·이미지)가 하나라도 실패하면 레이아웃 단언 전에 원인을 그대로 보고한다."""
    page = browser.new_page(viewport={"width": width, "height": height})
    failed: list[str] = []
    page.on(
        "requestfailed",
        lambda req: (
            req.url.startswith(base_url)
            and req.url != base_url + "api/session"
            and failed.append(f"{req.url} {req.failure}")
        ),
    )
    page.on(
        "response",
        lambda res: (
            res.url.startswith(base_url)
            and res.url != base_url + "api/session"
            and res.status >= 400
            and failed.append(f"{res.url} HTTP {res.status}")
        ),
    )
    if page_errors is not None:
        page.on("pageerror", lambda err: page_errors.append(str(err)))
    page.route("**/api/session", lambda route: route.fulfill(status=401))
    page.goto(base_url, wait_until="networkidle")
    assert not failed, f"asset load failed: {failed}"
    return page


def assert_no_horizontal_overflow(page: Page, label: str) -> None:
    metrics = page.evaluate(
        """() => {
            const sheet = document.querySelector('.sheet-panel');
            const sheetOverflow = sheet ? sheet.scrollWidth > sheet.clientWidth + 1 : false;
            return {
                vw: window.innerWidth,
                docScrollW: document.documentElement.scrollWidth,
                sheetScrollW: sheet ? sheet.scrollWidth : null,
                sheetClientW: sheet ? sheet.clientWidth : null,
                sheetOverflow,
            };
        }"""
    )
    assert metrics["docScrollW"] <= metrics["vw"], f"{label}: doc overflow {metrics}"
    assert not metrics["sheetOverflow"], f"{label}: sheet overflow {metrics}"


class QuietHandler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, format: str, *args) -> None:
        pass


class SnapshotServer(http.server.ThreadingHTTPServer):
    # 기본 대기열 5는 병렬 실행 때 연결을 끊어 CSS 없이 그려진 페이지를 레이아웃 실패로 보이게 한다
    request_queue_size = 256


def serve_build_snapshot(directory: Path) -> SnapshotServer:
    """다른 세션의 재빌드와 섞이지 않도록 복사해 둔 빌드 디렉터리를 빈 포트에 띄운다."""
    if not (directory / "index.html").is_file():
        raise RuntimeError(f"HEYAGENT_PREVIEW_DIR has no index.html: {directory}")
    handler = functools.partial(QuietHandler, directory=str(directory))
    server = SnapshotServer(("127.0.0.1", 0), handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server


def check_signup(browser, base):
    page = browser.new_page(viewport={"width": 320, "height": 800})
    page.set_default_timeout(5000)
    writes = []

    def handle(route):
        path = route.request.url.split("/api/")[-1]
        if path.endswith("/favourite"):
            writes.append(route)
            return
        if path == "auth/codes/preview":
            route.fulfill(
                json={"recovery": route.request.post_data_json["code"] == "recover"}
            )
            return
        route.fulfill(
            json={
                "session": {"id": 1, "admin": False},
                "inbox": [],
                "people": [
                    {
                        "id": "a",
                        "name": "Aya",
                        "city": "Tokyo",
                        "language": "ja",
                        "traits": ["반말"],
                        "status": "Hi",
                        "about": "Hello",
                        "favourite": False,
                    }
                ],
            }.get(path, {})
        )

    page.route("**/api/**", handle)
    for token, label in [
        ("invite", "패스키로 가입하기"),
        ("recover", "이 기기에 패스키 추가"),
    ]:
        page.goto(base + "?flow=" + token + "#code=" + token)
        page.get_by_text(label).wait_for()
        assert "#" not in page.url
        page.get_by_text("운영자는 저장된", exact=False).wait_for()
    page.goto(base + "?inbox")
    page.get_by_text("첫 편지를 보내 볼까요?").wait_for()
    page.get_by_text("펜팔 찾기").first.click()
    page.get_by_text("영어", exact=True).click()
    page.get_by_text("조건에 맞는 펜팔이 없어요.").wait_for()
    page.get_by_text("일본어", exact=True).click()
    page.set_viewport_size({"width": 568, "height": 320})
    page.evaluate("document.documentElement.style.fontSize = '150%'")
    page.get_by_role("button", name="성향 선택").click()
    sheet = page.get_by_role("dialog")
    reset = sheet.get_by_role("button", name="전체")
    reset.wait_for()
    page.wait_for_timeout(450)
    assert reset.bounding_box()["y"] >= 0, "trait reset is clipped"
    sheet.get_by_role("button", name="반말").click()
    sheet.get_by_role("button", name="적용 (1명)").click()
    sheet.wait_for(state="hidden")
    page.get_by_role("button", name="성향 선택 (1개 적용됨)").click()
    sheet.get_by_role("button", name="전체").click()
    sheet.get_by_role("button", name="적용 (1명)").click()
    sheet.wait_for(state="hidden")
    page.get_by_text("Aya", exact=True).click()
    page.get_by_role("heading", name="Aya 프로필", exact=True).wait_for()
    assert page.get_by_role("dialog").count() == 0
    button = page.get_by_role("button", name="즐겨찾기", exact=True)
    button.evaluate("b => { b.click(); b.click() }")
    page.wait_for_timeout(200)
    assert len(writes) == 1 and button.is_disabled()
    writes[0].fulfill(status=204)
    page.get_by_role("button", name="즐겨찾기 해제", exact=True).wait_for()
    page.close()


def check_composer(browser, base, width, scale):
    page = browser.new_page(viewport={"width": width, "height": 820})
    page.set_default_timeout(4500)
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))

    pending = []
    reads = []
    delivered = []
    page.add_init_script("""const realFetch=window.fetch;
    window.payloads=[];
    window.fetch=async (url,opts)=>{
      if(opts?.body instanceof FormData){
       const form=await new Request(new URL(url,location.href),opts).formData();
       const part=form.get('text');
       window.payloads.push([typeof part==='string'?part:await part.text(),form.getAll('photos').length]);
      }
      return realFetch(url,opts);
    };""")

    def api(route):
        path = route.request.url.split("/api/")[-1]
        if path.startswith("threads/haruka/read/"):
            reads.append(path)
        if path == "threads/haruka":
            if route.request.method == "POST":
                delivered.append(
                    {
                        "id": str(len(delivered) + 1),
                        "body": [["sent"]],
                        "notes": [],
                        "photos": [],
                        "from": "user",
                        "sent": "2026-01-01T10:00:00Z",
                    }
                )
            elif len(delivered) == 2 and not pending:
                pending.append(route)
                return
        route.fulfill(
            json={
                "session": {"id": 1, "admin": False},
                "auth/codes/preview": {"recovery": False},
                "inbox": [],
                "people": [
                    {
                        "name": "haruka",
                        "id": "haruka",
                        "language": "ja",
                        "zone": "Asia/Tokyo",
                        "traits": ["반말"],
                        "city": "Tokyo",
                        "status": "a" * 200,
                        "about": "b" * 200,
                    }
                ],
                "threads/haruka": {"letters": delivered or None, "state": "empty"},
            }.get(path, {})
        )

    page.route("**/api/**", api)

    def check():
        page.evaluate("s=>document.documentElement.style.fontSize=s+'%'", scale)
        page.wait_for_timeout(300)
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), (
            page.evaluate("document.documentElement.scrollWidth")
        )

    page.goto(base + "/#code=synthetic")
    page.get_by_text("패스키로 가입하기").wait_for()
    assert "#" not in page.url
    check()
    page.goto(base + "/?test")
    page.get_by_text("첫 편지를 보내 볼까요?").wait_for()
    check()
    page.get_by_text("펜팔 찾기").first.click()
    page.get_by_text("haruka", exact=True).first.wait_for()
    check()
    page.get_by_text("haruka", exact=True).first.click()
    page.get_by_role("heading", name="haruka 프로필", exact=True).wait_for()
    assert page.get_by_role("dialog").count() == 0
    check()
    page.get_by_role("button", name="이전 화면으로", exact=True).click()
    page.get_by_text("haruka", exact=True).first.wait_for()
    page.get_by_text("haruka", exact=True).first.click()
    page.get_by_role("heading", name="haruka 프로필", exact=True).wait_for()
    page.get_by_text("편지함 열기").click()
    page.get_by_text("첫 편지에 오늘", exact=False).wait_for()
    page.get_by_role("button", name="편지 쓰기", exact=True).click()
    field = page.get_by_label("편지 내용")
    field.fill("가" * 2001)
    send = page.get_by_role("button", name="편지 보내기")
    assert send.is_disabled()
    field.fill("가" * 2000)
    assert send.is_enabled()
    check()
    draft = "가" * 1998 + "\n끝"
    field.fill(draft)
    send.click()
    page.get_by_text("sent", exact=True).wait_for()
    assert page.evaluate("window.payloads[0]") == [draft, 0], "multiline"
    page.get_by_role("dialog").wait_for(state="hidden")
    page.get_by_role("button", name="편지 쓰기", exact=True).click()
    field.fill("")
    assert send.is_disabled()
    jpg = page.evaluate(
        """()=>{let c=document.createElement('canvas'); c.width=1600; c.height=900; return c.toDataURL('image/jpeg').split(',')[1]}"""
    )
    import base64

    file = {
        "name": "test.jpg",
        "mimeType": "image/jpeg",
        "buffer": base64.b64decode(jpg),
    }
    page.locator("input[type=file]").set_input_files([file, file])
    page.get_by_label("2번째 사진 삭제").wait_for()
    assert send.is_enabled()
    assert page.locator("input[type=file]").is_disabled()
    check()
    send.click()
    page.get_by_role("dialog").wait_for(state="hidden")
    assert page.evaluate("window.payloads[1]") == ["", 2]
    page.get_by_role("button", name="돌아가기", exact=True).click()
    page.get_by_text("haruka", exact=True).first.wait_for()
    assert pending
    pending[0].fulfill(
        json={
            "state": "delivered",
            "letters": [{"id": "3", "from": "persona", "read": None}],
        }
    )
    page.wait_for_timeout(300)
    assert not reads, "late read"
    assert not errors, errors
    page.close()


def check_admin(browser, base, width, scale):
    page = browser.new_page(viewport={"width": width, "height": 800})
    page.set_default_timeout(5000)
    name = "x" * 200
    report = {
        "time": "2026-01-01T08:00:00Z", "limit": 0, "paused": True, "models": [],
        "scheduler": "active", "people": [], "queue": [], "languages": {},
        "users": [{"id": "1", "name": name, "handle": "a"}],
    }
    def handle(route):
        path = route.request.url.split("/api/")[-1]
        route.fulfill(json={"session": {"id": 1, "admin": True},
                            "admin/world-status": report}.get(path, []))
    page.route("**/api/**", handle)
    page.goto(base)
    page.evaluate("s=>document.documentElement.style.fontSize=s+'%'", scale)
    page.get_by_role("button", name="관리", exact=True).click()
    page.locator("p").filter(has_text=name).first.wait_for()
    assert_no_horizontal_overflow(page, "admin")
    page.close()


def main() -> int:
    static_srv = None
    base_url = os.environ.get("HEYAGENT_PREVIEW_URL")
    if not base_url:
        preview_dir = Path(os.environ.get("HEYAGENT_PREVIEW_DIR", ROOT / "web/build"))
        static_srv = serve_build_snapshot(preview_dir)
        base_url = f"http://127.0.0.1:{static_srv.server_address[1]}/"

    try:
        with sync_playwright() as pw:
            browser = launch_browser(pw)
            for url in (base_url, (ROOT / "prototype/index.html").as_uri()):
                for width, scale in ((360, 100), (320, 150)):
                    errors = []
                    page = open_app(
                        browser, url, width=width, height=720, page_errors=errors
                    )
                    page.evaluate(
                        "scale => document.documentElement.style.fontSize = scale",
                        f"{scale}%",
                    )
                    heading = page.get_by_role("heading", name="Hey Agent", exact=True)
                    assert heading.is_visible(), f"Missing heyagent heading at {url}"
                    assert page.get_by_text("AI 펜팔", exact=False).first.is_visible()
                    margin_top = page.get_by_text("AI 펜팔", exact=False).first.evaluate(
                        "el => parseFloat(getComputedStyle(el).marginTop)"
                    )
                    assert margin_top >= 8, f"Tailwind margin utility overridden: {margin_top}px at {url}"
                    assert_no_horizontal_overflow(page, f"{url} {width}px {scale}%")
                    heading.evaluate("node => node.textContent = 'x'.repeat(200)")
                    assert_no_horizontal_overflow(page, "long heading")
                    assert not errors, errors
                    page.close()
            check_signup(browser, base_url)
            for width, scale in ((360, 100), (320, 150)):
                check_admin(browser, base_url, width, scale)
                check_composer(browser, base_url.rstrip("/"), width, scale)
            browser.close()
        print("browser_layout_test: PASS (HTTP, file, 320px/150%, 360px, long heading)")
        return 0
    finally:
        if static_srv is not None:
            static_srv.shutdown()


if __name__ == "__main__":
    sys.exit(main())

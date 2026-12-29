#!/usr/bin/env python3
"""Layout and offline preview smoke checks for heyagent."""

from __future__ import annotations

import functools
import http.server
import json
import os
import re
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
    STATIC_ROUTES = {
        "/login": "/login.html",
        "/landing": "/landing.html",
        "/inbox": "/inbox.html",
        "/pool": "/pool.html",
        "/notes": "/notes.html",
        "/notifications": "/notifications.html",
        "/profile": "/profile.html",
        "/admin": "/admin.html",
        "/admin/world": "/admin/world.html",
        "/admin/persona": "/admin/persona.html",
    }

    def do_GET(self) -> None:
        raw_path, sep, query = self.path.partition("?")
        if raw_path in self.STATIC_ROUTES:
            self.path = f"{self.STATIC_ROUTES[raw_path]}{sep}{query}"
        elif raw_path.startswith("/threads/") or raw_path.startswith("/pool/"):
            self.path = f"/200.html{sep}{query}"
        super().do_GET()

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
    page.get_by_text("Aya", exact=True).click()
    page.get_by_role("heading", name="Aya 프로필", exact=True).wait_for()
    assert page.get_by_role("heading", name="한눈에 보기").count() == 0
    clipped = page.evaluate(
        """() => Array.from(document.querySelector('[data-profile-scroll]')?.children ?? [])
            .filter(el => el.scrollHeight > el.clientHeight + 2).length"""
    )
    assert clipped == 0, f"PartnerProfile scroll child clipped: {clipped}"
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
                        "quote": "a" * 200,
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
    page.wait_for_url("**/inbox")
    page.get_by_text("첫 편지를 보내 볼까요?").wait_for()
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


def check_compose_draft_persistence(browser, base):
    context = browser.new_context(viewport={"width": 320, "height": 820})
    context.set_default_timeout(4500)
    state = {"user": 1, "delivered": []}

    def api(route):
        path = route.request.url.split("/api/")[-1]
        if path == "auth/logout":
            return route.fulfill(status=204)
        if path == "threads/haruka" and route.request.method == "POST":
            state["delivered"].append({"id": "1", "body": [["sent"]], "notes": [], "photos": [], "from": "user", "sent": "2026-01-01T10:00:00Z"})
            return route.fulfill(json={})
        route.fulfill(json={"session": {"id": state["user"], "admin": False}, "inbox": [], "people": [{"name": "haruka", "id": "haruka", "language": "ja", "zone": "Asia/Tokyo", "traits": ["반말"], "city": "Tokyo", "status": "s", "about": "a"}], "threads/haruka": {"letters": state["delivered"] or None, "state": "empty"}}.get(path, {}))

    context.route("**/api/**", api)
    errors = []

    def open_tab():
        p = context.new_page()
        p.on("pageerror", lambda e: errors.append(str(e)))
        p.goto(base.rstrip("/") + "/")
        p.evaluate("document.documentElement.style.fontSize = '150%'")
        return p

    draft_text = "실수로 닫아도 남는 편지\n둘째 줄"
    p1 = open_tab()
    p1.get_by_text("첫 편지를 보내 볼까요?").wait_for()
    p1.get_by_text("펜팔 찾기").first.click()
    p1.get_by_text("haruka", exact=True).first.click()
    p1.get_by_text("편지함 열기").click()
    p1.get_by_role("button", name="편지 쓰기", exact=True).click()
    p1.get_by_label("편지 내용").fill(draft_text)
    p1.get_by_text("임시 저장됨", exact=True).wait_for()
    assert_no_horizontal_overflow(p1, "compose draft 320/150")
    p1.close()

    # 탭 재오픈 시 우편함 '작성 중' 카드 및 시트 본문 복원 확인
    p2 = open_tab()
    p2.get_by_text("작성 중", exact=True).wait_for()
    assert_no_horizontal_overflow(p2, "inbox draft card 320/150")
    p2.get_by_role("button").filter(has_text="haruka").first.click()
    p2.get_by_text("작성 중이던 초안이 저장되어 있어요", exact=True).wait_for()
    assert_no_horizontal_overflow(p2, "thread draft hint 320/150")
    p2.get_by_role("button", name="편지 쓰기", exact=True).click()
    assert p2.get_by_label("편지 내용").input_value() == draft_text
    p2.close()

    # 다른 계정 세션 격리 확인
    state["user"] = 2
    p3 = open_tab()
    p3.get_by_text("첫 편지를 보내 볼까요?").wait_for()
    assert p3.get_by_text("작성 중", exact=True).count() == 0
    p3.close()

    # 발송 완료 후 초안 제거 + 기존 대화 카드 '초안 저장됨' 단일 노출 + 로그아웃 정리 확인
    state["user"] = 1
    p4 = open_tab()
    p4.get_by_role("button").filter(has_text="haruka").first.click()
    p4.get_by_role("button", name="편지 쓰기", exact=True).click()
    p4.get_by_role("button", name="편지 보내기").click()
    p4.get_by_text("sent", exact=True).wait_for()
    p4.reload()
    p4.get_by_text("sent", exact=True).wait_for()
    p4.goto(base.rstrip("/") + "/inbox")
    p4.evaluate("document.documentElement.style.fontSize = '150%'")
    p4.get_by_text("첫 편지를 보내 볼까요?").wait_for()
    assert p4.get_by_text("작성 중", exact=True).count() == 0
    p4.route("**/api/inbox", lambda r: r.fulfill(json=[{"personaId": "haruka", "name": "haruka", "preview": "hello", "unread": 0, "state": "delivered", "city": "Tokyo", "language": "ja", "zone": "Asia/Tokyo"}]))
    p4.get_by_text("펜팔 찾기").first.click()
    p4.get_by_text("haruka", exact=True).first.click()
    p4.get_by_text("편지함 열기").click()
    p4.get_by_role("button", name="편지 쓰기", exact=True).click()
    p4.get_by_label("편지 내용").fill("기존 대화 초안")
    p4.get_by_text("임시 저장됨", exact=True).wait_for()
    p4.keyboard.press("Escape")
    p4.get_by_role("dialog").wait_for(state="hidden")
    p4.get_by_role("button", name="돌아가기", exact=True).click()
    p4.get_by_role("link", name="우편함").first.click()
    p4.get_by_text("초안 저장됨", exact=True).wait_for()
    assert p4.get_by_role("button").filter(has_text="haruka").count() == 1
    assert p4.get_by_text("작성 중", exact=True).count() == 0
    assert_no_horizontal_overflow(p4, "existing thread draft badge 320/150")
    p4.get_by_role("navigation", name="주 메뉴").get_by_role("link", name="내 프로필", exact=True).click()
    p4.get_by_role("button", name="로그아웃", exact=True).click()
    p4.get_by_role("button", name="패스키로 로그인").wait_for()
    assert p4.evaluate("Object.keys(localStorage).filter(k => k.startsWith('heyagent:draft:'))") == []
    assert not errors, errors
    context.close()


def check_admin(browser, base, width, scale):
    page = browser.new_page(viewport={"width": width, "height": 800})
    page.set_default_timeout(5000)
    name = "x" * 200
    report = {
        "time": "2026-01-01T08:00:00Z", "limit": 0, "paused": True, "models": [],
        "workerEnabled": False,
        "availableModels": ["gemini-helium", "gemini-3.1-flash-lite-preview-2026-06"],
        "modelCatalog": [
            {
                "id": "gemini-helium",
                "inputMicros": 750000,
                "cachedInputMicros": 75000,
                "outputMicros": 3750000,
                "thinkingMicros": 3750000,
                "cap": 2048,
                "level": "low",
                "replyMaxMicros": 24360,
                "worldMaxMicros": 13680,
                "isDefault": True,
            },
            {
                "id": "gemini-3.1-flash-lite-preview-2026-06",
                "inputMicros": 100000,
                "outputMicros": 400000,
                "thinkingMicros": 800000,
                "cap": 512,
                "replyMaxMicros": 2429,
                "worldMaxMicros": 1130,
            },
        ],
        "scheduler": "active", "people": [], "queue": [], "languages": {},
        "users": [{"id": "1", "name": name, "handle": "a"}],
    }
    def handle(route):
        path = route.request.url.split("/api/")[-1]
        route.fulfill(json={"session": {"id": 1, "admin": True},
                            "admin/world-status": report}.get(path, []))
    page.route("**/api/**", handle)
    page.goto(f"{base.rstrip('/')}/admin", wait_until="networkidle")
    page.evaluate("s=>document.documentElement.style.fontSize=s+'%'", scale)
    page.locator("p").filter(has_text=name).first.wait_for()
    assert_no_horizontal_overflow(page, "admin")
    page.close()


def check_css_and_motion(browser, base: str) -> None:
    for reduced in (False, True):
        context = browser.new_context(
            viewport={"width": 390, "height": 844},
            reduced_motion="reduce" if reduced else "no-preference",
        )
        page = context.new_page()
        page.set_default_timeout(5000)
        errors: list[str] = []
        page.on("pageerror", lambda err: errors.append(str(err)))

        def handle(route):
            path = route.request.url.split("/api/")[-1]
            if path.startswith("avatars/"):
                route.fulfill(status=404)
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
        page.goto(base, wait_until="networkidle")
        empty_copy = page.get_by_text("나와 취향이 맞는 펜팔을 찾아보세요.", exact=False)
        empty_copy.wait_for()
        canvas_bg = page.locator("[data-tone='T1']").first.evaluate(
            "el => getComputedStyle(el).backgroundColor"
        )
        assert canvas_bg == "rgb(239, 244, 242)", f"Cool Sage --canvas missing: {canvas_bg}"
        margins = empty_copy.evaluate(
            "el => { const s = getComputedStyle(el); return [parseFloat(s.marginTop), parseFloat(s.marginBottom)]; }"
        )
        assert margins[0] >= 8 and margins[1] >= 16, f"inbox margins overridden: {margins}"
        header_box = page.locator("[data-slot='action-bar']").first.bounding_box()
        card_box = page.locator("[data-slot='card']").first.bounding_box()
        assert header_box is not None and card_box is not None
        assert card_box["y"] > header_box["y"] + header_box["height"] + 40, (
            f"empty inbox card should be vertically balanced below header: {header_box}, {card_box}"
        )

        semibold_el = page.locator(".font-semibold").first
        weight = semibold_el.evaluate("el => getComputedStyle(el).fontWeight")
        assert weight == "600", f"font-semibold overridden: {weight}"

        if not reduced:
            dur = page.evaluate(
                "() => getComputedStyle(document.querySelector('nav a')).transitionDuration"
            )
            seconds = float(dur.split(",")[0].strip().rstrip("s"))
            assert seconds > 0.05, f"expected nav link transition under normal motion: {dur}"
        else:
            dur = page.evaluate(
                "() => getComputedStyle(document.querySelector('nav a')).transitionDuration"
            )
            seconds = float(dur.split(",")[0].strip().rstrip("s"))
            assert seconds <= 0.001, f"reduced-motion not applied: {dur}"

        def indicator_x() -> float:
            box = page.locator("[data-nav-indicator]").bounding_box()
            assert box is not None, "BottomNav indicator missing"
            return box["x"]

        x_inbox = indicator_x()
        nav_width = page.locator("nav[aria-label='주 메뉴']").bounding_box()["width"]
        page.get_by_role("navigation", name="주 메뉴").get_by_role("link", name="펜팔 찾기", exact=True).click()
        page.wait_for_url("**/pool")
        if reduced:
            page.wait_for_timeout(40)
            x_pool = indicator_x()
            assert x_pool > x_inbox + nav_width * 0.2, (
                f"reduced-motion indicator did not jump immediately: {x_inbox} -> {x_pool}"
            )
        else:
            page.wait_for_timeout(360)
            x_pool = indicator_x()
        page.get_by_role("navigation", name="주 메뉴").get_by_role("link", name="내 프로필", exact=True).click()
        page.wait_for_url("**/profile")
        page.wait_for_timeout(40 if reduced else 360)
        x_profile = indicator_x()
        assert x_inbox < x_pool < x_profile, (
            f"BottomNav indicator geometry did not advance: {x_inbox}, {x_pool}, {x_profile}"
        )

        # BottomSheet/ModalDialog slide motion and ToastLayer smoke
        page.get_by_role("navigation", name="주 메뉴").get_by_role("link", name="펜팔 찾기", exact=True).click()
        all_lang_bg = page.get_by_role("group", name="언어 필터").get_by_role("button", name="전체", exact=True).evaluate(
            "el => getComputedStyle(el).backgroundColor"
        )
        assert all_lang_bg == "rgb(22, 107, 91)", f"active filter pill should be teal accent: {all_lang_bg}"
        page.get_by_text("Aya", exact=True).click()
        page.get_by_role("button", name="즐겨찾기", exact=True).click()
        toast = page.locator("[popover] [role='status']").first
        toast.wait_for(state="visible")
        assert "담았어요" in toast.inner_text(), toast.inner_text()
        page.get_by_role("button", name="편지함 열기", exact=True).click()
        page.get_by_role("button", name="편지 쓰기", exact=True).click()
        sheet_panel = page.get_by_role("dialog").locator("[role='presentation']")
        sheet_panel.wait_for(state="visible")
        if not reduced:
            # Confirm an active fly/transform animation starts on sheet open
            page.wait_for_timeout(40)
            has_motion = sheet_panel.evaluate(
                "el => el.getAnimations().length > 0 || getComputedStyle(el).transform !== 'none'"
            )
            assert has_motion, "bottom sheet opened without transition/animation"
        page.keyboard.press("Escape")
        page.get_by_role("dialog").wait_for(state="detached")
        assert not errors, errors
        context.close()


def check_avatar_fallback_and_notes(browser, base: str) -> None:
    page = browser.new_page(viewport={"width": 320, "height": 568})
    page.set_default_timeout(5000)
    errors: list[str] = []
    page.on("pageerror", lambda err: errors.append(str(err)))
    notes_state = [
        {
            "id": "10",
            "persona": "p1",
            "language": "ja",
            "kind": "correction",
            "original": "昨日は楽しかった",
            "context": "昨日は楽しかった。また話そう。",
            "suggestion": "昨日はとても楽しかった",
            "alternative": "",
            "tone": "자연스럽게",
            "explanation": "강조를 덧붙이면 더 좋아요.",
            "saved": True,
        }
    ]

    def handle(route):
        path = route.request.url.split("/api/")[-1]
        if path.startswith("avatars/"):
            route.fulfill(status=404)
            return
        if path == "notes/10" and route.request.method == "DELETE":
            notes_state.clear()
            route.fulfill(status=204)
            return
        route.fulfill(
            json={
                "session": {"id": 1, "admin": False},
                "inbox": [],
                "notes": notes_state,
                "people": [
                    {
                        "id": "p1",
                        "name": "はるか",
                        "city": "도쿄",
                        "language": "ja",
                        "zone": "Asia/Tokyo",
                        "traits": ["담백함"],
                        "status": "필름 인화 중",
                        "about": "사진을 찍어요",
                        "favourite": True,
                    },
                    {
                        "id": "p2",
                        "name": "Aya",
                        "city": "오사카",
                        "language": "ja",
                        "zone": "Asia/Tokyo",
                        "traits": ["담백함"],
                        "status": "산책",
                        "about": "커피를 좋아해요",
                        "favourite": False,
                    },
                    {
                        "id": "p3",
                        "name": "Ben",
                        "city": "런던",
                        "language": "en",
                        "zone": "Europe/London",
                        "traits": ["담백함"],
                        "status": "독서",
                        "about": "책을 읽어요",
                        "favourite": False,
                    },
                ],
                "threads/p1": {
                    "state": "delivered",
                    "letters": [
                        {
                            "id": "1",
                            "sent": "2026-01-01T01:00:00Z",
                            "from": "persona",
                            "body": [["First sentence.", "Second sentence."]],
                            "notes": [
                                {"id": "10", "kind": "correction", "paragraph": 1, "sentence": 1},
                                {"id": "11", "kind": "nuance", "paragraph": 1, "sentence": 2},
                            ],
                            "photos": [],
                        }
                    ],
                },
                "notes/11": {
                    "id": "11",
                    "persona": "p1",
                    "language": "ja",
                    "kind": "nuance",
                    "original": "Second sentence.",
                    "context": "First sentence. Second sentence.",
                    "suggestion": "Another nuance.",
                    "alternative": "",
                    "tone": "부드럽게",
                    "explanation": "어감 설명",
                    "saved": False,
                },
            }.get(path, {})
        )

    page.route("**/api/**", handle)
    page.goto(base, wait_until="networkidle")
    page.evaluate("document.documentElement.style.fontSize = '150%'")

    # P1 list and P2 grid distinct 404 avatar initial fallbacks
    page.get_by_role("navigation", name="주 메뉴").get_by_role("link", name="펜팔 찾기", exact=True).click()
    for mode_label in ("리스트 보기", "2열 보기"):
        page.get_by_role("button", name=mode_label, exact=True).click()
        badges = page.locator("[data-photo-fallback='initial']")
        badges.nth(2).wait_for(state="visible")
        assert badges.count() >= 3, f"expected >=3 initial fallbacks in {mode_label}"
        texts = [badges.nth(i).inner_text().strip() for i in range(badges.count())]
        assert len(set(texts)) >= 3, f"avatar fallbacks not distinct: {texts}"
        assert all("✉" not in t for t in texts), f"unexpected mail icon fallback: {texts}"

    # PartnerProfile favourite=true at 320px/150% keeps open-thread button unclipped
    page.get_by_role("button", name="はるか").first.click()
    open_btn = page.get_by_role("button", name="편지함 열기", exact=True)
    open_btn.wait_for()
    box = open_btn.bounding_box()
    svg_box = open_btn.locator("svg").bounding_box()
    assert box and box["width"] >= 140, f"편지함 열기 squeezed: {box}"
    assert svg_box and svg_box["width"] >= 8, f"편지함 열기 icon collapsed: {svg_box}"
    assert_no_horizontal_overflow(page, "PartnerProfile 320/150 fav=true")

    # Thread typography (.pp-letter-font sans), note dot kinds, and popover tooltip
    open_btn.click()
    prose = page.locator(".pp-letter-font").first
    prose.wait_for()
    font_family = prose.evaluate("el => getComputedStyle(el).fontFamily")
    assert "Mincho" not in font_family and "Georgia" not in font_family, font_family
    corr_dot_color = (
        page.get_by_role("button", name="표현 노트", exact=True)
        .locator("span[aria-hidden='true']")
        .evaluate("el => getComputedStyle(el).backgroundColor")
    )
    nuance_dot_color = (
        page.get_by_role("button", name="어감 노트", exact=True)
        .locator("span[aria-hidden='true']")
        .evaluate("el => getComputedStyle(el).backgroundColor")
    )
    assert corr_dot_color != nuance_dot_color, (
        f"correction and nuance note dots share backgroundColor: {corr_dot_color}"
    )

    info_btn = page.get_by_role("button", name="답장 리듬 안내", exact=True)
    info_btn.click()
    popover = page.locator("[popover]:has([role='tooltip'])")
    popover.wait_for(state="attached")
    assert popover.evaluate("el => el.matches(':popover-open')"), "tooltip not in top layer"
    assert info_btn.evaluate("el => el === document.activeElement"), "tooltip stole focus"
    page.keyboard.press("Escape")
    popover.wait_for(state="detached")

    # Saved-note deletion focus fallback to heading
    page.get_by_role("button", name="돌아가기", exact=True).click()
    page.get_by_role("navigation", name="주 메뉴").get_by_role("link", name="표현 노트", exact=True).click()
    page.get_by_text("昨日はとても楽しかった", exact=True).click()
    page.get_by_role("dialog").wait_for()
    page.get_by_role("button", name="보관함에서 삭제", exact=True).click()
    page.get_by_text("아직 저장한 표현이 없어요", exact=True).wait_for()
    page.keyboard.press("Escape")
    page.get_by_role("dialog").wait_for(state="detached")
    page.wait_for_function(
        "() => document.activeElement?.tagName === 'H1' && document.activeElement?.textContent?.trim() === '표현 노트'"
    )
    assert not errors, errors
    page.close()


def check_admin_and_world_desktop(browser, base: str) -> None:
    def make_report(paused: bool, worker_enabled: bool, long_text: bool = False):
        filler = "z" * 200 if long_text else "사진 현상소"
        return {
            "time": "2026-12-02T09:00:00Z",
            "limit": 5_000_000,
            "paused": paused,
            "workerEnabled": worker_enabled,
            "models": ["gemini-helium"],
            "availableModels": ["gemini-helium", "gemini-3.1-flash-lite-preview-2026-06"],
            "modelCatalog": [
                {
                    "id": "gemini-helium",
                    "inputMicros": 750000,
                    "cachedInputMicros": 75000,
                    "outputMicros": 3750000,
                    "thinkingMicros": 3750000,
                    "cap": 2048,
                    "level": "low",
                    "replyMaxMicros": 24360,
                    "worldMaxMicros": 13680,
                    "isDefault": True,
                },
                {
                    "id": "gemini-3.1-flash-lite-preview-2026-06",
                    "inputMicros": 100000,
                    "outputMicros": 400000,
                    "thinkingMicros": 800000,
                    "cap": 512,
                    "replyMaxMicros": 2429,
                    "worldMaxMicros": 1130,
                },
            ],
            "scheduler": "active",
            "lastActive": "2026-12-01T09:00:00Z",
            "languages": {"p1": "ja", "p2": "en"},
            "users": [{"id": "1", "name": "y" * 200 if long_text else "Alice", "handle": "alice"}],
            "queue": [],
            "people": [
                {
                    "id": "p1",
                    "name": "はるか",
                    "city": "도쿄",
                    "country": "일본",
                    "language": "ja",
                    "job": filler,
                    "zone": "Asia/Tokyo",
                    "status": "ok",
                    "catchup": False,
                    "headline": filler,
                    "goal": filler,
                    "next": "2026-12-04T09:00:00Z",
                    "retry": None,
                    "lease": None,
                    "pending": 1,
                    "completed": 2,
                    "anchors": {"meal": "카레", "commute": "자전거", "detail": "노을"},
                    "episodes": [
                        {"date": "2026-12-01", "kind": "routine_variation", "text": "평온한 하루"},
                        {"date": "2026-11-28", "kind": "goal_progress_or_hiccup", "text": "필름 스캔"},
                        {"date": "2026-11-25", "kind": "unexpected_happening", "text": "작은 전시"},
                    ],
                    "events": [{"date": "2026-12-01", "workId": "film-1", "kind": "watched"}],
                },
                {
                    "id": "p2",
                    "name": "Ben",
                    "city": "런던",
                    "country": "영국",
                    "language": "en",
                    "job": "서점원",
                    "zone": "Europe/London",
                    "status": "paused",
                    "catchup": False,
                    "headline": "책 정리",
                    "goal": "서평 쓰기",
                    "next": "2026-12-05T09:00:00Z",
                    "retry": None,
                    "lease": None,
                    "pending": 0,
                    "completed": 1,
                    "anchors": {"meal": "스프", "commute": "도보", "detail": "빗소리"},
                    "episodes": [],
                    "events": [],
                },
            ],
        }

    for badge, headline, paused, worker_enabled in (
        ("일시중지됨", "AI 실행 일시중지 · 일상 갱신 정지", True, True),
        ("자동 처리 꺼짐", "자동 처리 꺼짐 · 일상 갱신 정지", False, False),
    ):
        page = browser.new_page(viewport={"width": 1280, "height": 800})
        page.set_default_timeout(5000)
        errors: list[str] = []
        page.on("pageerror", lambda err: errors.append(str(err)))
        rep = make_report(paused=paused, worker_enabled=worker_enabled)
        page.route(
            "**/api/**",
            lambda route: route.fulfill(
                json={
                    "session": {"id": 1, "admin": True},
                    "admin/world-status": rep,
                    "admin/llm-calls": [],
                }.get(route.request.url.split("/api/")[-1], [])
            ),
        )
        page.goto(base.rstrip("/") + "/admin", wait_until="networkidle")
        page.get_by_text(headline, exact=True).wait_for()
        page.get_by_text(badge, exact=True).first.wait_for()
        main_box = page.locator("main").bounding_box()
        assert main_box and main_box["width"] >= 900, f"/admin too narrow: {main_box}"
        assert page.locator("progress").count() <= 2
        assert page.locator("details").count() <= 4
        assert not errors, errors
        page.close()

    # /admin/world wide desktop check + content checks (list-only + bulk bar + inline actions)
    page = browser.new_page(viewport={"width": 1280, "height": 800})
    page.set_default_timeout(5000)
    errors = []
    page.on("pageerror", lambda err: errors.append(str(err)))
    rep = make_report(paused=False, worker_enabled=False)
    page.route(
        "**/api/**",
        lambda route: route.fulfill(
            json={
                "session": {"id": 1, "admin": True},
                "admin/world-status": rep,
                "admin/llm-calls": [],
            }.get(route.request.url.split("/api/")[-1], [])
        ),
    )
    page.goto(base.rstrip("/") + "/admin/world", wait_until="networkidle")
    main_box = page.locator("main").bounding_box()
    assert main_box and main_box["width"] >= 900, f"/admin/world too narrow: {main_box}"
    assert page.locator("table").is_visible(), "world timeline table missing"
    assert page.get_by_label("이름 또는 도시 검색").is_visible(), "search input missing"
    assert page.locator("th", has_text="빠른 작업").count() == 0, "빠른 작업 column must be removed (A1)"
    for text in ("평온", "진전", "해프닝", "활성 전체 하루 갱신"):
        page.get_by_text(text, exact=False).first.wait_for()
    assert "`" not in page.locator("main").inner_text(), "literal backtick in world view"
    assert not errors, errors
    page.close()

    # /admin/world budget-exhausted check: bulk tick button must be disabled when limit == 0
    page = browser.new_page(viewport={"width": 1280, "height": 800})
    page.set_default_timeout(5000)
    errors = []
    page.on("pageerror", lambda err: errors.append(str(err)))
    rep_exhausted = make_report(paused=False, worker_enabled=True)
    rep_exhausted["limit"] = 0
    page.route(
        "**/api/**",
        lambda route: route.fulfill(
            json={
                "session": {"id": 1, "admin": True},
                "admin/world-status": rep_exhausted,
                "admin/llm-calls": [],
            }.get(route.request.url.split("/api/")[-1], [])
        ),
    )
    page.goto(base.rstrip("/") + "/admin/world", wait_until="networkidle")
    manual_btn = page.get_by_role("button", name=re.compile(r"활성 전체 하루 갱신")).first
    manual_btn.wait_for(state="visible")
    assert manual_btn.is_disabled(), "활성 전체 하루 갱신 button must be disabled when budget limit is 0"
    assert not errors, errors
    page.close()

    # Mobile overflow check on /admin, /admin/world, and /admin/persona with 200-char strings
    def make_persona_detail(long_text: bool = False):
        filler = "z" * 200 if long_text else "조용한 사진관 산책"
        return {
            "id": "p1",
            "version": 1,
            "asOf": "2026-12-01",
            "profile": {
                "name": "はるか",
                "handle": "@haruka",
                "language": "ja",
                "gender": "female",
                "birthDate": "1999-01-12",
                "age": 27,
                "hometown": "도쿄",
                "city": "도쿄",
                "country": "일본",
                "zone": "Asia/Tokyo",
                "distanceKm": 1160,
                "replyTempo": "half_day_to_day",
                "scheduleProfile": "weekday_office",
                "photoCadence": "frequent",
                "paceLabel": "반나절~하루",
                "traits": ["담백함"],
                "interests": ["필름 사진"],
                "dislikes": ["단체 스포츠"],
                "quote": filler,
                "aboutNative": filler,
                "about": filler,
                "hometownNote": filler,
                "avatarPhotoId": "p1-avatar",
                "visualBrief": "자연광",
            },
            "initialWorldState": {
                "currentStatus": "산책 중",
                "activeGoalNote": "필름 한 롤",
                "anchors": {"meal": "카레", "commute": "자전거", "detail": "노을"},
            },
            "base": {
                "upbringingAndHabit": filler,
                "educationAndWork": filler,
                "weekdayAndWeekendRoutine": filler,
                "moneyContradiction": {"usual": "절약", "exception": "필름"},
                "people": [{"id": "p0", "relationship": "동료 유이", "history": filler}],
                "voice": {
                    "register": "담백한 반말",
                    "lengthRhythm": "짧은 문단",
                    "humorEmoji": "이모지 적음",
                    "avoids": ["과장"],
                    "sampleLetters": {
                        "ordinaryDay": filler,
                        "afterLongSilence": filler,
                        "disagreementOrBoundary": filler,
                    },
                },
            },
            "trusted": [{"key": "regret", "minToneStage": 2, "detail": filler}],
            "boundaries": ["실명 비공개"],
            "photoCatalog": [{"id": "ph1", "tags": ["walk"], "caption": filler}],
        }

    page = browser.new_page(viewport={"width": 1280, "height": 800})
    page.set_default_timeout(5000)
    errors = []
    page.on("pageerror", lambda err: errors.append(str(err)))
    rep_p = make_report(paused=False, worker_enabled=True)
    detail_p = make_persona_detail(long_text=False)
    page.route(
        "**/api/**",
        lambda route: (
            route.fulfill(status=404)
            if "/api/avatars/" in route.request.url
            else route.fulfill(
                json={
                    "session": {"id": 1, "admin": True},
                    "admin/world-status": rep_p,
                    "admin/personas/p1": detail_p,
                }.get(route.request.url.split("/api/")[-1], [])
            )
        ),
    )
    page.goto(base.rstrip("/") + "/admin/persona?id=p1", wait_until="networkidle")
    main_box = page.locator("main").bounding_box()
    assert main_box and main_box["width"] >= 900, f"/admin/persona too narrow: {main_box}"
    page.locator("[data-photo-fallback='initial']").first.wait_for(state="visible")
    # Default tab: 일상 · 기억
    for text in ("오늘의 장면", "계절별 연대기", "지나온 시간"):
        page.get_by_text(text, exact=False).first.wait_for()
    assert page.locator("article svg[viewBox='0 0 240 120']").count() == 1, "scenic hero SVG missing"
    # Switch to 페르소나 설정 tab
    page.get_by_role("tab", name="페르소나 설정").click()
    for text in ("친밀도 단계와 속내 해금", "말투 · 대화 원칙", "공통 안전 원칙 자동 적용", "대표 예시 편지 3통", "프롬프트 미리보기", "한 줄 답장 테스트"):
        page.get_by_text(text, exact=False).first.wait_for()
    assert "플러팅" not in page.locator("main").inner_text(), "flirting label must stay excluded"
    assert not errors, errors
    page.close()

    for route_path in ("/admin", "/admin/world", "/admin/persona?id=p1"):
        for width, scale in ((360, 100), (320, 150)):
            page = browser.new_page(viewport={"width": width, "height": 640})
            page.set_default_timeout(5000)
            mobile_errors: list[str] = []
            page.on("pageerror", lambda err: mobile_errors.append(str(err)))
            rep_long = make_report(paused=True, worker_enabled=False, long_text=True)
            detail_long = make_persona_detail(long_text=True)
            page.route(
                "**/api/**",
                lambda route: route.fulfill(
                    json={
                        "session": {"id": 1, "admin": True},
                        "admin/world-status": rep_long,
                        "admin/llm-calls": [],
                        "admin/personas/p1": detail_long,
                    }.get(route.request.url.split("/api/")[-1], [])
                ),
            )
            page.goto(base.rstrip("/") + route_path, wait_until="networkidle")
            page.evaluate("s => document.documentElement.style.fontSize = s + '%'", scale)
            page.wait_for_timeout(150)
            assert_no_horizontal_overflow(page, f"{route_path} {width}/{scale}")
            assert not mobile_errors, mobile_errors
            page.close()


def check_admin_persona_edit_flows(browser, base: str) -> None:
    def make_person(pid: str, name: str, headline: str) -> dict:
        return {
            "id": pid,
            "name": name,
            "city": "도쿄" if pid == "p1" else "런던",
            "job": "사진가",
            "language": "ja" if pid == "p1" else "en",
            "catchup": False,
            "status": "ok",
            "headline": headline,
            "goal": "목표",
            "next": "2026-12-04T06:00:00Z",
            "retry": None,
            "lease": None,
            "anchors": {"meal": "카레", "commute": "자전거", "detail": "노을"},
            "pending": 0,
            "completed": 1,
            "seasonDigests": [],
            "episodes": [],
            "events": [
                {
                    "date": "2026-12-20",
                    "workId": "perfect_days",
                    "kind": "watched",
                    "title": "Perfect Days",
                    "category": "film",
                    "source": "catalog",
                },
                {
                    "date": "2026-12-22",
                    "workId": "kitchen",
                    "kind": "recommended",
                    "title": "Kitchen (Banana Yoshimoto)",
                    "category": "book",
                    "source": "catalog",
                },
            ],
        }

    def make_detail(pid: str, name: str, quote: str, overridden: bool) -> dict:
        lang = "ja" if pid == "p1" else "en"
        return {
            "id": pid,
            "version": 1,
            "asOf": "2026-12-01",
            "overridden": overridden,
            "profile": {
                "name": name,
                "handle": f"@{pid}",
                "age": 26,
                "birthDate": "1999-01-12",
                "gender": "female",
                "hometown": "도쿄",
                "city": "도쿄",
                "country": "일본",
                "hometownNote": "골목",
                "aboutNative": "テスト紹介",
                "about": "소개",
                "quote": quote,
                "zone": "Asia/Tokyo",
                "distanceKm": 1150,
                "replyTempo": "half_day_to_day",
                "scheduleProfile": "weekday_office",
                "paceLabel": "반나절~하루",
                "photoCadence": "occasional",
                "language": lang,
                "languageVariety": "ja_standard" if lang == "ja" else "en_uk",
                "voiceRegister": "casual_plain",
                "traits": ["담백함"],
                "interests": ["사진"],
                "dislikes": ["과장"],
                "avatarPhotoId": f"{pid}-avatar",
                "visualBrief": "자연광",
            },
            "initialWorldState": {
                "currentStatus": "산책 중",
                "activeGoalNote": "필름 한 롤",
                "anchors": {"meal": "카레", "commute": "자전거", "detail": "노을"},
            },
            "base": {
                "upbringingAndHabit": "메모",
                "educationAndWork": "사진가",
                "weekdayAndWeekendRoutine": "출근",
                "moneyContradiction": {"usual": "절약", "exception": "필름"},
                "people": [
                    {"id": "r1", "relationship": "동료 유이", "history": "함께 일함"},
                    {"id": "r2", "relationship": "친구 미나", "history": "오랜 친구"},
                    {"id": "r3", "relationship": "가족", "history": "본가"},
                ],
                "voice": {
                    "register": "담백한 반말",
                    "lengthRhythm": "짧은 문단",
                    "humorEmoji": "이모지 적음",
                    "avoids": ["과장"],
                    "sampleLetters": {
                        "ordinaryDay": "안부",
                        "afterLongSilence": "오랜만",
                        "disagreementOrBoundary": "정중 거절",
                    },
                },
            },
            "trusted": [{"key": "regret", "minToneStage": 2, "detail": "속내"}],
            "boundaries": ["실명 비공개"],
            "photoCatalog": [{"id": "ph1", "tags": ["walk"], "caption": "산책"}],
        }

    people = [
        make_person("p1", "はるか", "p1 오늘 산책"),
        make_person("p2", "Claire", "p2 런던 비"),
    ]
    details = {
        "p1": make_detail("p1", "はるか", "원본 한 줄 소개", False),
        "p2": make_detail("p2", "Claire", "London note", False),
    }
    requests: list[tuple[str, str]] = []

    def make_report() -> dict:
        return {
            "languages": {"p1": "ja", "p2": "en"},
            "workerEnabled": True,
            "time": "2026-12-02T12:00:00Z",
            "limit": 1_000_000,
            "paused": False,
            "models": ["gemini-helium"],
            "scheduler": "active",
            "lastActive": "2026-12-02T11:00:00Z",
            "people": people,
            "users": [],
            "queue": [],
        }

    def handle(route):
        url = route.request.url
        path = url.split("/api/")[-1].split("?")[0]
        method = route.request.method
        if path.startswith("avatars/"):
            route.fulfill(status=404)
            return
        if path == "admin/world/p1/scene" and method == "PATCH":
            payload = json.loads(route.request.post_data or "{}")
            requests.append((method, path))
            people[0]["headline"] = payload.get("headline", people[0]["headline"])
            route.fulfill(status=204)
            return
        if path == "admin/personas/p1/override" and method == "PUT":
            payload = json.loads(route.request.post_data or "{}")
            requests.append((method, path))
            details["p1"] = make_detail(
                "p1", "はるか", payload.get("quote", "원본 한 줄 소개"), True
            )
            route.fulfill(json=details["p1"])
            return
        if path == "admin/personas/p1/override" and method == "DELETE":
            requests.append((method, path))
            details["p1"] = make_detail("p1", "はるか", "원본 한 줄 소개", False)
            route.fulfill(status=204)
            return
        route.fulfill(
            json={
                "session": {"id": 1, "admin": True},
                "admin/world-status": make_report(),
                "admin/llm-calls": [],
                "admin/personas/p1": details["p1"],
                "admin/personas/p2": details["p2"],
            }.get(path, [])
        )

    page = browser.new_page(viewport={"width": 1280, "height": 800})
    page.set_default_timeout(5000)
    errors: list[str] = []
    page.on("pageerror", lambda err: errors.append(str(err)))
    page.route("**/api/**", handle)

    page.goto(base.rstrip("/") + "/admin/persona?id=p1", wait_until="networkidle")
    page.get_by_text("p1 오늘 산책", exact=True).wait_for()

    # Verify W4 5-column recommended works table and category/status filters.
    for col in ("분류", "작품", "상태", "출처", "날짜"):
        assert page.locator("th", has_text=col).count() == 1, f"W4 column {col} missing"
    assert page.get_by_text("Perfect Days", exact=True).count() == 1
    page.get_by_role("button", name="영화", exact=True).click()
    assert page.get_by_text("Perfect Days", exact=True).count() == 1
    assert page.get_by_text("Kitchen (Banana Yoshimoto)", exact=True).count() == 0
    page.get_by_role("combobox", name="감상 상태 필터").select_option("scheduled")
    assert page.get_by_text("조건에 맞는 추천 작품이 없어요.", exact=True).count() == 1
    page.get_by_role("button", name="전체", exact=True).click()
    page.get_by_role("combobox", name="감상 상태 필터").select_option("all")

    # Open scene edit, mutate draft, switch to next persona -> edit form must reset.
    page.get_by_role("button", name="편집", exact=True).first.click()
    page.get_by_label("현재 근황", exact=True).fill("임시 수정")
    page.get_by_role("link", name="다음 펜팔").click()
    page.wait_for_url(f"{base.rstrip('/')}/admin/persona?id=p2")
    page.get_by_text("p2 런던 비", exact=True).wait_for()
    assert page.get_by_label("현재 근황", exact=True).count() == 0, "scene edit draft leaked across personas"

    # Go back to p1, edit and save scene -> PATCH /admin/world/p1/scene.
    page.get_by_role("link", name="이전 펜팔").click()
    page.wait_for_url(f"{base.rstrip('/')}/admin/persona?id=p1")
    page.get_by_text("p1 오늘 산책", exact=True).wait_for()
    page.get_by_role("button", name="편집", exact=True).first.click()
    page.get_by_label("현재 근황", exact=True).fill("저장된 근황")
    page.get_by_role("button", name="저장", exact=True).click()
    page.get_by_text("저장된 근황", exact=True).wait_for()
    assert ("PATCH", "admin/world/p1/scene") in requests, f"missing scene PATCH: {requests}"

    # Switch to 페르소나 설정 tab, edit quote and save -> PUT /override.
    page.get_by_role("tab", name="페르소나 설정").click()
    page.get_by_role("button", name="편집", exact=True).first.click()
    page.get_by_label("한 줄 소개", exact=True).fill("새 한 줄 소개")
    page.get_by_role("button", name="저장", exact=True).click()
    page.get_by_text("YAML 오버라이드됨", exact=True).first.wait_for()
    assert ("PUT", "admin/personas/p1/override") in requests, f"missing override PUT: {requests}"

    # Reset button opens confirmation modal; Cancel must not send DELETE.
    page.get_by_role("button", name="기본값으로 되돌리기", exact=True).click()
    dialog = page.get_by_role("dialog")
    dialog.wait_for(state="visible")
    dialog.get_by_role("button", name="취소", exact=True).click()
    dialog.wait_for(state="hidden")
    assert ("DELETE", "admin/personas/p1/override") not in requests, "DELETE fired on cancel"

    # Confirming reset sends DELETE /override and clears override badge.
    page.get_by_role("button", name="기본값으로 되돌리기", exact=True).click()
    dialog = page.get_by_role("dialog")
    dialog.wait_for(state="visible")
    dialog.get_by_role("button", name="되돌리기", exact=True).click()
    dialog.wait_for(state="hidden")
    page.get_by_text("기본 YAML", exact=True).first.wait_for()
    assert ("DELETE", "admin/personas/p1/override") in requests, f"missing override DELETE: {requests}"

    assert_no_horizontal_overflow(page, "admin persona edit 1280")
    page.set_viewport_size({"width": 360, "height": 720})
    page.wait_for_timeout(150)
    assert_no_horizontal_overflow(page, "admin persona edit 360")
    assert not errors, errors
    page.close()


def check_router_navigation(browser, base: str) -> None:
    context = browser.new_context(viewport={"width": 390, "height": 844})
    page = context.new_page()
    page.set_default_timeout(5000)
    errors: list[str] = []
    page.on("pageerror", lambda err: errors.append(str(err)))

    person = {
        "id": "haruka",
        "name": "はるか",
        "city": "도쿄",
        "zone": "Asia/Tokyo",
        "distance": 1150,
        "pace": "반나절~하루",
        "language": "ja",
        "status": "퇴근길",
        "quote": "테스트 한마디",
        "traits": ["담백함"],
        "about": "도쿄에서 사진 찍고 있어요.",
        "favourite": False,
    }
    report = {
        "time": "2026-12-02T12:00:00Z",
        "limit": 10,
        "spent": 0.1,
        "held": 0,
        "paused": False,
        "workerEnabled": True,
        "models": ["gemini-helium"],
        "availableModels": ["gemini-helium", "gemini-3.1-flash-lite-preview-2026-06"],
        "modelCatalog": [
            {
                "id": "gemini-helium",
                "inputMicros": 750000,
                "cachedInputMicros": 75000,
                "outputMicros": 3750000,
                "thinkingMicros": 3750000,
                "cap": 2048,
                "level": "low",
                "replyMaxMicros": 24360,
                "worldMaxMicros": 13680,
                "isDefault": True,
            },
            {
                "id": "gemini-3.1-flash-lite-preview-2026-06",
                "inputMicros": 100000,
                "outputMicros": 400000,
                "thinkingMicros": 800000,
                "cap": 512,
                "replyMaxMicros": 2429,
                "worldMaxMicros": 1130,
            },
        ],
        "scheduler": "active",
        "people": [
            {
                "id": "haruka",
                "name": "はるか",
                "city": "도쿄",
                "country": "일본",
                "language": "ja",
                "zone": "Asia/Tokyo",
                "job": "사진가",
                "dailyAnchors": {"meal": "라멘", "commute": "전철", "detail": "필름"},
                "episodes": [],
                "events": [],
            }
        ],
        "queue": [],
        "languages": {},
        "users": [{"id": "1", "name": "Tester", "handle": "tester"}],
    }
    persona_detail = {
        "id": "haruka",
        "version": 1,
        "asOf": "2026-12-01",
        "profile": {
            "name": "はるか",
            "handle": "@haruka",
            "language": "ja",
            "gender": "female",
            "birthDate": "1999-01-12",
            "age": 27,
            "hometown": "도쿄",
            "city": "도쿄",
            "country": "일본",
            "zone": "Asia/Tokyo",
            "distanceKm": 1160,
            "replyTempo": "half_day_to_day",
            "scheduleProfile": "weekday_office",
            "photoCadence": "frequent",
            "paceLabel": "반나절~하루",
            "traits": ["담백함"],
            "interests": ["사진"],
            "dislikes": ["단체 스포츠"],
            "quote": "테스트 한마디",
            "aboutNative": "テスト紹介",
            "about": "테스트 소개",
            "hometownNote": "도쿄 소개",
            "avatarPhotoId": "haruka-avatar",
            "visualBrief": "자연광",
        },
        "initialWorldState": {
            "currentStatus": "산책 중",
            "activeGoalNote": "필름 한 롤",
            "anchors": {"meal": "라멘", "commute": "전철", "detail": "필름"},
        },
        "base": {
            "upbringingAndHabit": "습관",
            "educationAndWork": "사진가",
            "weekdayAndWeekendRoutine": "루틴",
            "moneyContradiction": {"usual": "절약", "exception": "필름"},
            "people": [],
            "voice": {
                "register": "담백한 반말",
                "lengthRhythm": "짧은 문단",
                "humorEmoji": "이모지 적음",
                "avoids": ["과장"],
                "sampleLetters": {
                    "ordinaryDay": "평범한 하루",
                    "afterLongSilence": "오랜만",
                    "disagreementOrBoundary": "다른 생각",
                },
            },
        },
        "trusted": [],
        "boundaries": ["실명 비공개"],
        "photoCatalog": [],
    }

    def handle(route):
        url = route.request.url
        if "/api/avatars/" in url:
            route.fulfill(status=404, body="")
            return
        path = url.split("/api/")[-1].split("?")[0]
        route.fulfill(
            json={
                "session": {"id": 1, "admin": True},
                "people": [person],
                "inbox": [],
                "threads/haruka": {"state": "empty", "due": None, "letters": []},
                "notifications": {"items": [], "unread": 0},
                "notes": [],
                "profile": {
                    "display_name": "Tester",
                    "handle": "tester",
                    "city": "서울",
                    "bio": "",
                    "interests": [],
                    "japanese_level": 1,
                    "english_level": 2,
                },
                "admin/world-status": report,
                "admin/llm-calls": [],
                "admin/personas/haruka": persona_detail,
            }.get(path, {})
        )

    # Unauthenticated / and /inbox redirect directly to /landing
    anon_ctx = browser.new_context(viewport={"width": 390, "height": 844})
    anon_page = anon_ctx.new_page()
    anon_page.set_default_timeout(5000)
    anon_page.on("pageerror", lambda err: errors.append(str(err)))
    anon_page.route("**/api/session", lambda route: route.fulfill(status=401))
    anon_page.goto(base, wait_until="networkidle")
    anon_page.wait_for_url(f"{base.rstrip('/')}/landing")
    anon_page.get_by_role("heading", name="AI와 천천히 펜팔하며 일본어 · 영어 익히기", exact=True).wait_for()
    anon_page.goto(f"{base.rstrip('/')}/inbox", wait_until="networkidle")
    anon_page.wait_for_url(f"{base.rstrip('/')}/landing")
    anon_ctx.close()

    # Delayed /api/session on / shows loading state without flashing the landing heading
    session_gate = {}

    def delayed_handle(route):
        url = route.request.url
        path = url.split("/api/")[-1].split("?")[0]
        if path == "session":
            session_gate["route"] = route
            return
        handle(route)

    boot_ctx = browser.new_context(viewport={"width": 390, "height": 844})
    boot_page = boot_ctx.new_page()
    boot_page.set_default_timeout(5000)
    boot_page.on("pageerror", lambda err: errors.append(str(err)))
    boot_page.route("**/api/**", delayed_handle)
    boot_page.goto(base, wait_until="domcontentloaded")
    boot_page.get_by_role("status").wait_for()
    assert boot_page.get_by_role("heading", name="AI와 천천히 펜팔하며 일본어 · 영어 익히기", exact=True).count() == 0
    deadline = 50
    while "route" not in session_gate and deadline > 0:
        boot_page.wait_for_timeout(50)
        deadline -= 1
    assert "route" in session_gate, "delayed /api/session request was never issued"
    session_gate["route"].fulfill(json={"id": 1, "admin": True})
    boot_page.wait_for_url(f"{base.rstrip('/')}/inbox")
    assert boot_page.get_by_role("heading", name="AI와 천천히 펜팔하며 일본어 · 영어 익히기", exact=True).count() == 0
    boot_ctx.close()

    page.route("**/api/**", handle)
    page.goto(base, wait_until="networkidle")
    page.wait_for_url(f"{base.rstrip('/')}/inbox")
    assert page.get_by_role("button", name="관리", exact=True).count() == 0, "inbox header must not show admin button"
    header_sizes = []
    for path, title in (("/inbox", "우편함"), ("/pool", "펜팔 찾기"), ("/notes", "표현 노트"), ("/profile", "내 프로필")):
        if path != "/inbox":
            page.get_by_role("navigation", name="주 메뉴").get_by_role("link", name=title, exact=True).click()
            page.wait_for_url(f"{base.rstrip('/')}{path}")
        h1 = page.get_by_role("heading", level=1, name=title, exact=True)
        h1.wait_for()
        header_sizes.append(h1.evaluate("el => getComputedStyle(el).fontSize"))
        assert page.get_by_role("button", name="알림").count() == 1, f"{path} must have single header alert button"
    assert len(set(header_sizes)) == 1, f"tab header h1 font sizes must match: {header_sizes}"

    nav = page.get_by_role("navigation", name="주 메뉴")
    nav.get_by_role("link", name="펜팔 찾기", exact=True).click()
    page.wait_for_url(f"{base.rstrip('/')}/pool")
    quote_el = page.get_by_text("테스트 한마디", exact=True)
    quote_el.wait_for()
    assert quote_el.get_attribute("lang") == "ja", "native quote must declare language attribute"
    assert "pp-letter-font" in (quote_el.get_attribute("class") or ""), "native quote must use pp-letter-font"
    assert page.get_by_text("퇴근길", exact=False).count() == 0, "pool list must not expose world current_status"
    page.get_by_role("button", name="はるか").first.click()
    page.wait_for_url(f"{base.rstrip('/')}/pool/haruka")
    page.get_by_role("button", name="편지함 열기", exact=True).click()
    page.wait_for_url(f"{base.rstrip('/')}/threads/haruka")
    page.go_back()
    page.wait_for_url(f"{base.rstrip('/')}/pool/haruka")
    page.go_forward()
    page.wait_for_url(f"{base.rstrip('/')}/threads/haruka")

    # Deep links for dynamic routes + admin SPA transition without full document reload
    page.goto(f"{base.rstrip('/')}/threads/haruka", wait_until="networkidle")
    page.get_by_role("button", name="편지 쓰기", exact=True).wait_for()
    page.goto(f"{base.rstrip('/')}/pool/haruka", wait_until="networkidle")
    page.get_by_role("button", name="편지함 열기", exact=True).wait_for()

    # Remaining user routes and admin SPA routes
    page.goto(f"{base.rstrip('/')}/notes", wait_until="networkidle")
    page.get_by_role("heading", name="표현 노트").wait_for()
    page.get_by_role("button", name="알림").click()
    page.wait_for_url(f"{base.rstrip('/')}/notifications")
    page.goto(f"{base.rstrip('/')}/profile", wait_until="networkidle")
    assert page.locator("[data-slot='card']").count() == 1, "profile details must render in one unified card"
    page.get_by_role("button", name="프로필 수정", exact=True).click()
    dispatch_ime_enter = """(el, isComposing) => {
        const ev = new KeyboardEvent('keydown', {
            key: 'Enter',
            isComposing,
            bubbles: true,
            cancelable: true,
        });
        Object.defineProperty(ev, 'keyCode', { value: 229 });
        el.dispatchEvent(ev);
    }"""
    interest_input = page.get_by_label("관심사", exact=True)
    interest_input.fill("영화")
    interest_input.evaluate(dispatch_ime_enter, True)
    interest_input.evaluate(dispatch_ime_enter, False)
    assert page.get_by_role("button", name="영화 삭제", exact=True).count() == 0, (
        "IME composing Enter must not add interest prematurely"
    )
    assert interest_input.input_value() == "영화"
    interest_input.press("Enter")
    assert page.get_by_role("button", name="영화 삭제", exact=True).count() == 1
    assert interest_input.input_value() == ""

    city_input = page.get_by_label("사는 도시", exact=True)
    city_input.fill("서울")
    city_input.evaluate(dispatch_ime_enter, True)
    city_input.evaluate(dispatch_ime_enter, False)
    assert city_input.get_attribute("aria-expanded") == "true", (
        "IME composing Enter must not select city prematurely"
    )
    city_input.press("Enter")
    assert city_input.get_attribute("aria-expanded") == "false"
    assert city_input.input_value() == "서울"
    page.get_by_role("button", name="내 프로필로", exact=True).click()
    page.get_by_role("button", name="로그아웃", exact=True).wait_for()
    assert page.get_by_role("button", name="랜딩 화면 보기", exact=True).count() == 0
    assert page.get_by_role("button", name="표현 노트", exact=True).count() == 0
    assert page.get_by_role("button", name="알림").count() == 1
    assert page.get_by_role("navigation", name="운영 메뉴").get_by_role("button", name="로그아웃", exact=True).count() == 0
    assert page.get_by_role("button", name="로그아웃", exact=True).count() == 1
    page.evaluate("() => { window.__spaMarker = 'alive'; }")
    page.get_by_role("navigation", name="운영 메뉴").get_by_role("button", name=re.compile(r"^운영 현황")).click()
    page.wait_for_url(f"{base.rstrip('/')}/admin")
    page.get_by_role("heading", name="운영 대시보드").wait_for()
    assert page.evaluate("() => window.__spaMarker") == "alive", "expected SPA navigation to /admin"
    model_group = page.get_by_role("radiogroup", name="사용할 AI 모델", exact=True)
    assert model_group.count() == 1
    assert model_group.get_by_text("gemini-helium", exact=True).is_visible()
    assert model_group.get_by_text("gemini-3.1-flash-lite-preview-2026-06", exact=True).is_visible()
    assert model_group.get_by_text("입력 $0.75 · 캐시 $0.075 · 출력 $3.75 / 1M", exact=True).is_visible()
    assert model_group.get_by_text("입력 $0.10 · 출력 $0.40 / 1M · 사고 $0.80 / 1M", exact=True).is_visible()
    assert model_group.get_by_text("답장 최대(사진 0장) $0.0244 · 일상 최대 $0.0137", exact=True).is_visible()
    assert_no_horizontal_overflow(page, "admin-multi-model")
    page.get_by_role("link", name="펜팔 관리", exact=True).click()
    page.wait_for_url(f"{base.rstrip('/')}/admin/world")
    page.get_by_role("link", name=re.compile(r"haruka|はるか")).first.click()
    page.wait_for_url(f"{base.rstrip('/')}/admin/persona?id=haruka")
    page.go_back()
    page.wait_for_url(f"{base.rstrip('/')}/admin/world")
    page.go_back()
    page.wait_for_url(f"{base.rstrip('/')}/admin")
    assert page.evaluate("() => window.__spaMarker") == "alive", "expected SPA navigation across /admin/*"
    page.goto(f"{base.rstrip('/')}/landing", wait_until="networkidle")
    page.get_by_role("heading", name="AI와 천천히 펜팔하며 일본어 · 영어 익히기", exact=True).wait_for()

    # Deep-link query param on /admin/persona?id=haruka
    page.goto(f"{base.rstrip('/')}/admin/persona?id=haruka", wait_until="networkidle")
    page.get_by_role("tab", name="일상 · 기억").wait_for()
    page.get_by_text("@haruka", exact=False).first.wait_for()
    page.get_by_role("tab", name="페르소나 설정").click()
    page.get_by_text("テスト紹介", exact=False).first.wait_for()

    # Deep-link error state and retry recovery when /api/people fails on /threads/haruka
    fail_people = {"enabled": True}

    def fail_handle(route):
        if fail_people["enabled"] and route.request.url.endswith("/api/people"):
            route.fulfill(status=500, body="error")
            return
        handle(route)

    err_page = context.new_page()
    err_page.set_default_timeout(5000)
    err_page.on("pageerror", lambda err: errors.append(str(err)))
    err_page.route("**/api/**", fail_handle)
    err_page.goto(f"{base.rstrip('/')}/threads/haruka", wait_until="networkidle")
    err_page.get_by_role("alert").wait_for()
    fail_people["enabled"] = False
    err_page.get_by_role("button", name="다시 시도", exact=True).click()
    err_page.get_by_role("button", name="편지 쓰기", exact=True).wait_for()
    err_page.close()

    assert not errors, errors
    context.close()


def check_desktop_user_layout(browser, base: str) -> None:
    context = browser.new_context(viewport={"width": 1280, "height": 800})
    page = context.new_page()
    page.set_default_timeout(5000)
    errors: list[str] = []
    page.on("pageerror", lambda err: errors.append(str(err)))

    person = {
        "id": "haruka",
        "name": "はるか",
        "city": "도쿄",
        "zone": "Asia/Tokyo",
        "distance": 1150,
        "pace": "반나절~하루",
        "language": "ja",
        "status": "퇴근길",
        "quote": "今日帰ったらすぐ寝るわ",
        "traits": ["담백함"],
        "interests": ["사진", "카페"],
        "about": "도쿄에서 사진 찍고 있어요.",
        "favourite": False,
    }
    inbox_row = {
        "personaId": "haruka",
        "name": "はるか",
        "city": "도쿄",
        "zone": "Asia/Tokyo",
        "distance": 1150,
        "language": "ja",
        "unread": 1,
        "preview": "元気にしてる？",
        "sent": "2026-12-01T09:00:00Z",
        "state": "delivered",
        "hasPhoto": False,
    }
    thread_data = {
        "state": "delivered",
        "letters": [
            {
                "id": "1",
                "sent": "2026-12-01T09:00:00Z",
                "from": "persona",
                "body": [["元気にしてる？"]],
                "notes": [],
                "photos": [],
                "read": False,
            }
        ],
    }

    posted_letters: list[str] = []

    def handle(route):
        url = route.request.url
        path = url.split("/api/")[-1].split("?")[0]
        if path == "session":
            route.fulfill(json={"id": 1, "admin": True})
        elif path == "inbox":
            route.fulfill(json=[inbox_row])
        elif path == "people":
            route.fulfill(json=[person])
        elif path == "threads/haruka":
            if route.request.method == "POST":
                posted_letters.append(path)
                inbox_row["preview"] = "인라인 테스트 답장"
                inbox_row["unread"] = 0
                thread_data["letters"].append(
                    {
                        "id": str(len(thread_data["letters"]) + 1),
                        "sent": "2026-12-01T10:00:00Z",
                        "from": "user",
                        "body": [["인라인 테스트 답장"]],
                        "notes": [],
                        "photos": [],
                        "read": False,
                    }
                )
                route.fulfill(json={})
            else:
                route.fulfill(json=thread_data)
        elif path == "notes":
            route.fulfill(json=[])
        elif path == "notifications":
            route.fulfill(json=[])
        elif path == "profile":
            route.fulfill(
                json={
                    "display_name": "Sample",
                    "city": "서울",
                    "bio": "안녕하세요",
                    "japanese_level": 2,
                    "english_level": 2,
                    "interests": ["사진"],
                }
            )
        else:
            route.fulfill(json={})

    page.route("**/api/**", handle)
    page.goto(f"{base.rstrip('/')}/inbox", wait_until="networkidle")
    frame_box = page.locator(".phone-frame").bounding_box()
    assert frame_box is not None and frame_box["width"] >= 1200, (
        f"desktop should expand .phone-frame to full viewport: {frame_box}"
    )
    assert page.get_by_role("navigation", name="사이드 메뉴").is_visible()
    assert not page.get_by_role("navigation", name="주 메뉴").is_visible()
    page.get_by_text("편지함을 선택해 읽어 보세요", exact=True).wait_for()
    assert_no_horizontal_overflow(page, "desktop /inbox")

    # 2-pane master-detail with inline composer on /threads/haruka
    page.goto(f"{base.rstrip('/')}/threads/haruka", wait_until="networkidle")
    assert page.get_by_role("complementary", name="우편함 목록").is_visible()
    assert page.get_by_role("navigation", name="사이드 메뉴").get_by_role("link", name=re.compile(r"^우편함")).get_attribute("aria-current") == "page"
    assert page.locator("[data-slot='sheet']").count() == 0
    assert page.get_by_role("dialog").count() == 0
    composer = page.get_by_label("편지 내용")
    composer.wait_for(state="visible")
    send_btn = page.get_by_role("button", name="편지 보내기", exact=True)
    assert send_btn.is_disabled()
    assert_no_horizontal_overflow(page, "desktop /threads/haruka")

    # Typing saves draft and enables send; expand toggles textarea height without inverted aria-pressed
    compact_box = composer.bounding_box()
    assert compact_box is not None
    composer.fill("인라인 테스트 답장")
    page.get_by_text("임시 저장됨", exact=True).wait_for()
    assert send_btn.is_enabled()
    expand_btn = page.get_by_role("button", name="크게 쓰기", exact=True)
    assert expand_btn.get_attribute("aria-pressed") is None
    expand_btn.click()
    collapse_btn = page.get_by_role("button", name="기본 크기", exact=True)
    collapse_btn.wait_for()
    assert collapse_btn.get_attribute("aria-pressed") is None
    expanded_box = composer.bounding_box()
    assert expanded_box is not None and expanded_box["height"] > compact_box["height"] + 60, (
        f"expanded textarea should grow visibly: {compact_box} -> {expanded_box}"
    )
    assert_no_horizontal_overflow(page, "desktop /threads/haruka expanded")
    collapse_btn.click()
    page.get_by_role("button", name="크게 쓰기", exact=True).wait_for()

    # Attach photo, resize across 1024px to mobile sheet (photo preserved), then return to desktop
    import base64

    jpg = page.evaluate(
        """()=>{let c=document.createElement('canvas'); c.width=400; c.height=300; return c.toDataURL('image/jpeg').split(',')[1]}"""
    )
    page.locator("input[type=file]").set_input_files(
        [{"name": "desktop.jpg", "mimeType": "image/jpeg", "buffer": base64.b64decode(jpg)}]
    )
    page.get_by_label("1번째 사진 삭제").wait_for()
    assert page.get_by_text("사진 첨부 (1/2)", exact=True).is_visible()
    page.set_viewport_size({"width": 390, "height": 844})
    page.get_by_role("button", name="편지 쓰기", exact=True).click()
    page.get_by_label("1번째 사진 삭제").wait_for()
    assert page.get_by_text("사진 첨부 (1/2)", exact=True).is_visible()
    page.keyboard.press("Escape")
    page.locator("[data-slot='sheet']").wait_for(state="detached")
    page.set_viewport_size({"width": 1280, "height": 800})
    page.get_by_label("1번째 사진 삭제").wait_for()
    page.get_by_label("1번째 사진 삭제").click()
    page.get_by_text("사진 첨부 (0/2)", exact=True).wait_for()

    # IME composing Ctrl/Meta+Enter does not submit; non-composing shortcut submits once and refreshes inbox pane
    dispatch_cmd_enter = """(el, isComposing) => {
        const ev = new KeyboardEvent('keydown', {
            key: 'Enter',
            ctrlKey: true,
            isComposing,
            bubbles: true,
            cancelable: true,
        });
        if (isComposing) {
            Object.defineProperty(ev, 'keyCode', { value: 229 });
        }
        el.dispatchEvent(ev);
    }"""
    composer.evaluate(dispatch_cmd_enter, True)
    page.wait_for_timeout(150)
    assert len(posted_letters) == 0, "IME composing Ctrl+Enter must not submit"
    composer.evaluate(dispatch_cmd_enter, False)
    page.get_by_text("인라인 테스트 답장", exact=True).first.wait_for()
    assert len(posted_letters) == 1
    assert composer.input_value() == ""
    page.get_by_role("complementary", name="우편함 목록").get_by_text("인라인 테스트 답장", exact=True).wait_for()
    assert page.locator("[data-slot='sheet']").count() == 0
    assert page.get_by_role("dialog").count() == 0

    # Unknown thread id keeps the desktop 2-pane (app) shell and renders not-found state
    page.goto(f"{base.rstrip('/')}/threads/unknown-id", wait_until="networkidle")
    assert page.get_by_role("complementary", name="우편함 목록").is_visible()
    page.get_by_role("heading", name="편지함을 찾을 수 없어요", exact=True).wait_for()

    for path in ("/pool", "/pool/haruka", "/notes", "/profile", "/notifications", "/landing", "/login"):
        page.goto(f"{base.rstrip('/')}{path}", wait_until="networkidle")
        assert_no_horizontal_overflow(page, f"desktop {path}")
        if path == "/pool":
            page.get_by_role("button", name="2열 보기", exact=True).click()
            assert_no_horizontal_overflow(page, "desktop /pool grid")
        if path == "/pool/haruka":
            assert page.get_by_role("navigation", name="사이드 메뉴").get_by_role("link", name="펜팔 찾기", exact=True).get_attribute("aria-current") == "page"

    # Tablet band (768x1024): .phone-frame stays 390px and /pool grid stays 2 columns
    tablet_ctx = browser.new_context(viewport={"width": 768, "height": 1024})
    tablet_page = tablet_ctx.new_page()
    tablet_page.set_default_timeout(5000)
    tablet_page.on("pageerror", lambda err: errors.append(str(err)))
    tablet_page.route("**/api/**", handle)
    tablet_page.goto(f"{base.rstrip('/')}/pool", wait_until="networkidle")
    tablet_page.get_by_role("button", name="2열 보기", exact=True).click()
    grid_cols = tablet_page.locator(".grid.grid-cols-2").first.evaluate(
        "el => getComputedStyle(el).gridTemplateColumns.trim().split(/\\s+/).length"
    )
    assert grid_cols == 2, f"tablet 768px /pool grid must stay 2 columns inside 390px frame, got {grid_cols}"
    tablet_ctx.close()

    assert not errors, errors
    context.close()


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
            for width, scale in ((360, 100), (320, 150)):
                errors = []
                page = open_app(
                    browser, base_url, width=width, height=720, page_errors=errors
                )
                page.evaluate(
                    "scale => document.documentElement.style.fontSize = scale",
                    f"{scale}%",
                )
                page.wait_for_url(f"{base_url.rstrip('/')}/landing")
                heading = page.get_by_role("heading", name="AI와 천천히 펜팔하며 일본어 · 영어 익히기", exact=True)
                heading.wait_for()
                assert heading.is_visible(), f"Missing landing heading at {base_url}"
                assert page.locator("header").get_by_text("heyagent", exact=True).is_visible()
                assert page.get_by_text("AI 펜팔", exact=False).first.is_visible()
                margin_top = page.get_by_text("바로바로 답장할 필요 없이", exact=False).first.evaluate(
                    "el => parseFloat(getComputedStyle(el).marginTop)"
                )
                assert margin_top >= 8, f"Tailwind margin utility overridden: {margin_top}px at {base_url}"
                assert_no_horizontal_overflow(page, f"{base_url} {width}px {scale}%")
                heading.evaluate("node => node.textContent = 'x'.repeat(200)")
                assert_no_horizontal_overflow(page, "long heading")
                assert not errors, errors
                page.close()
            check_signup(browser, base_url)
            check_css_and_motion(browser, base_url)
            check_avatar_fallback_and_notes(browser, base_url)
            check_admin_and_world_desktop(browser, base_url)
            check_admin_persona_edit_flows(browser, base_url)
            check_desktop_user_layout(browser, base_url)
            for width, scale in ((360, 100), (320, 150)):
                check_admin(browser, base_url, width, scale)
                check_composer(browser, base_url.rstrip("/"), width, scale)
            check_compose_draft_persistence(browser, base_url)
            check_router_navigation(browser, base_url)
            browser.close()
        print("browser_layout_test: PASS (HTTP, CSS, motion, fallback, wide admin/world)")
        return 0
    finally:
        if static_srv is not None:
            static_srv.shutdown()


if __name__ == "__main__":
    sys.exit(main())

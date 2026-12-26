from browser_layout_test import (
    serve_build_snapshot,
    launch_browser,
    assert_no_horizontal_overflow,
)
from pathlib import Path
from playwright.sync_api import sync_playwright

server = serve_build_snapshot(Path("web/build"))
with sync_playwright() as pw:
    b = launch_browser(pw)
    for width, scale in [(360, 100), (320, 150)]:
        page = b.new_page(viewport={"width": width, "height": 760})
        page.set_default_timeout(4000)
        errors = []
        page.on("pageerror", lambda e: errors.append(e.name))
        state = {"unread": 1}
        pending = []

        def handle(r):
            k = r.request.url.split("/api/")[-1]
            if k == "threads/a/read/1":
                assert r.request.method == "PUT"
                state["unread"] = 0
                r.fulfill(status=204)
                return
            if k == "threads/a" and r.request.method == "POST":
                r.fulfill(status=503)
                return
            if k.endswith("size=full"):
                pending.append(r)
                return
            if k.startswith(("photos/", "avatars/")):
                r.fulfill(
                    content_type="image/svg+xml",
                    body='<svg xmlns="http://www.w3.org/2000/svg" width="400" height="400"><circle cx="200" cy="200" r="100"/></svg>',
                )
                return
            r.fulfill(
                json={
                    "session": {"id": 1, "admin": False},
                    "people": [
                        {
                            "id": "a",
                            "name": "Aya",
                            "city": "Tokyo",
                            "zone": "Asia/Tokyo",
                            "traits": [],
                        }
                    ],
                    "inbox": [
                        {
                            "personaId": "a",
                            "name": "Aya",
                            "preview": "Hello",
                            "unread": state["unread"],
                        }
                    ],
                    "threads/a": {
                        "state": "delivered",
                        "letters": [
                            {
                                "id": "1",
                                "sent": "2026-01-01T01:00:00Z",
                                "from": "persona",
                                "body": [["Hi", "Nuance here."]],
                                "notes": [
                                    {"id": "1", "kind": "correction", "paragraph": 1, "sentence": 1},
                                    {"id": "2", "kind": "nuance", "paragraph": 1, "sentence": 2},
                                ],
                                "photos": ["one"],
                            }
                        ],
                    },
                    "notes/1": {
                        "id": "1",
                        "kind": "correction",
                        "original": "Hi",
                        "suggestion": "Hi!",
                        "explanation": "explanation",
                        "saved": False,
                    },
                    "notes/2": {
                        "id": "2",
                        "kind": "nuance",
                        "original": "Nuance here.",
                        "suggestion": "Warm tone.",
                        "explanation": "nuance explanation",
                        "saved": False,
                    },
                }.get(k, {})
            )

        page.route("**/api/**", handle)
        page.goto("http://127.0.0.1:" + str(server.server_port) + "/")
        page.evaluate("scale=>document.documentElement.style.fontSize=scale+'%'", scale)
        thread = page.get_by_role("button").filter(has_text="Aya")
        thread.get_by_text("1", exact=True).wait_for()
        thread.click()
        for title in ["첨부 사진 크게 보기", "표현 노트", "어감 노트"]:
            button = page.get_by_role("button", name=title, exact=True).first
            button.click()
            page.get_by_role("dialog").wait_for()
            if title == "표현 노트":
                page.get_by_text("표현 저장", exact=True).click()
                page.get_by_text("보관함에서 삭제").wait_for()
            elif title == "어감 노트":
                page.get_by_text("nuance explanation", exact=True).wait_for()
            else:
                page.locator("dialog img").wait_for(state="attached")
                close = page.get_by_role("button", name="닫기", exact=True)
                page.wait_for_timeout(450)
                before = close.bounding_box()
                pending.pop().fulfill(
                    content_type="image/svg+xml",
                    body='<svg xmlns="http://www.w3.org/2000/svg" width="500" height="800"/>',
                )
                page.locator("dialog img").evaluate("el=>el.decode()")
                assert close.bounding_box() == before, "button moved"
            assert_no_horizontal_overflow(page, title)
            page.keyboard.press("Escape")
            page.get_by_role("dialog").wait_for(state="detached")
            assert button.evaluate("b=>b===document.activeElement"), title
            assert not errors, errors

        page.get_by_role("button", name="편지 쓰기", exact=True).click()
        field = page.get_by_label("편지 내용")
        field.fill("synthetic unsent")
        page.get_by_text("편지 보내기", exact=True).click()
        page.get_by_text("전송을 확인하지 못했어요.", exact=False).wait_for()
        assert field.input_value() == "synthetic unsent"
        assert not errors, errors
        page.keyboard.press("Escape")
        page.get_by_role("dialog").wait_for(state="detached")
        page.get_by_role("button", name="돌아가기", exact=True).click()
        thread.wait_for()
        thread.get_by_text("1", exact=True).wait_for(state="detached")
        page.close()
        print("PASS", width, scale)
    b.close()
server.shutdown()

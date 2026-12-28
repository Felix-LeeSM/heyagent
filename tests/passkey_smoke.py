from playwright.sync_api import sync_playwright, Error
import re
import os
from browser_layout_test import launch_browser

from http.server import ThreadingHTTPServer, BaseHTTPRequestHandler
from http.client import HTTPConnection
from threading import Thread


def open_link(page, link):
    if not re.fullmatch(r"http://localhost:5173/#code=[A-Za-z0-9_-]{43}", link):
        raise RuntimeError("Invalid synthetic link")
    try:
        page.goto(link)
    except Error:
        raise RuntimeError("Synthetic link navigation failed") from None


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def forward(self):
        conn = HTTPConnection("127.0.0.1", 8080)
        conn.request(
            self.command,
            self.path,
            self.rfile.read(int(self.headers.get("Content-Length", 0))),
            dict(self.headers),
        )
        r = conn.getresponse()
        self.send_response(r.status)
        for k, v in r.getheaders():
            if k.lower() not in ["transfer-encoding", "connection"]:
                self.send_header(k, v)
        self.end_headers()
        try:
            self.wfile.write(r.read())
        except (ConnectionResetError, BrokenPipeError):
            pass
        conn.close()

    do_GET = do_POST = do_PUT = do_PATCH = do_DELETE = forward


server = ThreadingHTTPServer(("127.0.0.1", 5173), Handler)
Thread(target=server.serve_forever, daemon=True).start()
with sync_playwright() as pw:
    b = launch_browser(pw)

    def route(r):
        u = r.request.url
        if u.startswith("http://localhost:5173/"):
            r.continue_()
        else:
            r.abort()

    errors = []

    def device():
        p = b.new_page(viewport={"width": 320, "height": 800})
        p.set_default_timeout(6000)
        c = p.context.new_cdp_session(p)
        c.send("WebAuthn.enable")
        c.send(
            "WebAuthn.addVirtualAuthenticator",
            {
                "options": {
                    "protocol": "ctap2",
                    "transport": "internal",
                    "hasResidentKey": True,
                    "hasUserVerification": True,
                    "isUserVerified": True,
                    "automaticPresenceSimulation": True,
                }
            },
        )

        p.route("**/*", route)
        p.on("pageerror", lambda e: errors.append(e.name))
        return p

    p = device()
    open_link(p, "http://localhost:5173/#code=" + os.environ["HEYAGENT_BOOTSTRAP_CODE"])

    def click(t):
        p.get_by_role("button", name=t, exact=True).or_(
            p.get_by_role("link", name=t, exact=True)
        ).first.click()

    def check():
        p.wait_for_timeout(300)
        assert p.evaluate("document.documentElement.scrollWidth<=innerWidth")

    click("패스키로 가입하기")
    p.get_by_text("첫 편지를 보내 볼까요?").wait_for()
    p.evaluate("document.documentElement.style.fontSize='150%'")
    check()
    click("내 프로필")
    click("프로필 수정")
    p.get_by_label("이름", exact=True).fill("Sample")
    p.get_by_role("button", name="영어 숙련도 3단계 (모국어)").click()
    p.get_by_label("사는 도시").fill("c" * 100)
    check()
    p.get_by_role("button", name="도시 지우기").click()
    p.get_by_label("관심사", exact=True).fill("x" * 41)
    click("추가")
    p.get_by_role("alert").wait_for()
    assert p.get_by_label("관심사", exact=True).input_value() == "x" * 41
    p.get_by_label("관심사", exact=True).fill("rock, jazz")
    click("저장하기")
    p.get_by_text("프로필을 저장했어요.").wait_for()
    check()
    click("펜팔 찾기")
    p.get_by_role("button", name=re.compile("はるか")).click()
    click("편지함 열기")
    click("편지 쓰기")
    p.get_by_label("편지 내용").fill("test-unique-canary")
    click("편지 보내기")
    p.get_by_text("test-unique-canary", exact=True).wait_for()
    check()
    click("돌아가기")
    click("내 프로필")
    p.get_by_role("navigation", name="운영 메뉴").get_by_role("button", name=re.compile(r"^운영 현황")).click()
    p.get_by_text("운영 설정", exact=True).click()
    check()
    click("초대 발급 · 7일")
    link = p.get_by_label("발급한 링크").input_value()
    assert len(link.split("#code=")[-1]) == 43
    other = device()
    open_link(other, link)
    other.get_by_text("패스키로 가입하기").click()
    other.get_by_text("첫 편지를 보내 볼까요?").wait_for()
    other.get_by_role("navigation", name="주 메뉴").get_by_role("link", name="내 프로필", exact=True).click()
    other.get_by_role("heading", level=1, name="내 프로필", exact=True).wait_for()
    assert other.get_by_role("navigation", name="운영 메뉴").count() == 0
    assert other.get_by_role("button", name=re.compile(r"^운영 현황")).count() == 0
    assert (
        other.evaluate("async()=> (await fetch('/api/admin/world-status')).status")
        == 401
    )
    assert (
        other.evaluate(
            "async()=> (await (await fetch('/api/inbox')).json()??[]).length"
        )
        == 0
    )
    assert "#" not in other.url
    other.close()
    account = p.get_by_role("option", name=re.compile(r"^Sample #\d+$")).get_attribute(
        "value"
    )
    assert account
    p.get_by_label("복구할 계정").select_option(value=account)
    click("복구 링크 발급 · 24시간")
    new_device = device()
    open_link(new_device, p.get_by_label("발급한 링크").input_value())
    new_device.get_by_text("이 기기에 패스키 추가").click()
    new_device.get_by_text("test-unique-canary", exact=True).wait_for()
    new_device.close()
    click("로그아웃")
    click("패스키로 로그인")
    p.get_by_text("test-unique-canary", exact=True).wait_for()
    check()
    click("내 프로필")
    click("프로필 수정")
    assert p.get_by_label("이름", exact=True).input_value() == "Sample"
    p.get_by_role("button", name="rock, jazz 삭제", exact=True).wait_for()
    assert (
        p.get_by_role("button", name="영어 숙련도 3단계 (모국어)", exact=True).get_attribute(
            "aria-pressed"
        )
        == "true"
    )
    assert not errors, errors
    print("WebAuthn PASS")
    b.close()

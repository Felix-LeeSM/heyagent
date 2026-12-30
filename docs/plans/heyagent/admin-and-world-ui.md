---
type: Plan
title: heyagent 운영 대시보드·월드 뷰 UI 설계
description: 데스크톱 와이드 운영 대시보드(/admin)와 독립 월드 모델 화면(/admin/world, 펜팔들의 하루)의 분리 구조, 실효 가동 상태 배너, 16인×7일 타임라인·사건 밀도 보드, 프라이버시 격리 경계.
tags: [plan, heyagent, admin, world, ui]
status: draft
---

# 운영 대시보드·월드 뷰 UI 설계 <a id="admin-and-world-ui"></a>

일반 사용자 화면(10개 화면과 바텀시트 2종)은 모바일·태블릿(`< 1024px`)에서는 `.desk-stage > .phone-frame` 프레임(`390×820`) 안에서 렌더링하고, 데스크톱(`>= 1024px`)에서는 풀 뷰포트 워크스페이스로 확장해 좌측 고정 사이드바(`DesktopSidebar.svelte`), `/inbox`·`/threads/[id]` 2패널 마스터-디테일, 다단 `/pool`·`/notes` 그리드, 2단 `/pool/[id]`·`/landing`, 중앙 읽기 폭 제한(`/profile`, `/notifications`, `/login`, 바텀시트)으로 표시한다. 운영자 전용 화면(`/admin`·`/admin/world`)은 `max-w-6xl` 데스크톱 와이드 레이아웃으로 분리해 `360px`·`320px/150%`에서는 단일 컬럼으로 접히고 `1280px` 이상에서는 다단 대시보드로 표시한다.

## 라우트와 정적 임베드 <a id="routes"></a>

- 일반 사용자 화면은 SvelteKit 라우트 그룹 `web/src/routes/(app)/+layout.svelte`가 반응형 셸(`.desk-stage > .phone-frame > .app-shell`), 세션 초기화·리다이렉트(`web/src/lib/domain/routes.ts#resolveAppRedirect`), 모바일 하단 내비게이션(`BottomNav.svelte`, `< 1024px`), 데스크톱 좌측 사이드바(`DesktopSidebar.svelte`, `>= 1024px`)와 `/threads/[id]` 좌측 우편함 패널을 제공한다.
  - 정적 프리렌더 라우트: `/` (세션 게이트 진입 → `/inbox`·`/landing`·`/login`), `/login`·`/landing`(공개 경로), `/inbox`·`/pool`·`/notes`·`/notifications`·`/profile`(인증 경로).
  - 동적 라우트(`prerender = false`): `/pool/[personaId]`, `/threads/[personaId]`. 릴리스 서버(`web/embed.go`)는 `GET /threads/{id}`와 `GET /pool/{id}`에 `build/200.html` SPA 폴백을 반환한다.
- 운영자 화면은 공통 세션 가드 레이아웃 `web/src/routes/admin/+layout.svelte` 아래에서 실제 `<a href>` 링크(`OperatorHeader.svelte` 세그먼트 탭 바, `WorldTimelineScreen.svelte`, `AdminPersonaDetailScreen.svelte`)와 `page.url.searchParams` 반응형 동기화로 전환한다.
  - `web/src/routes/admin/+page.svelte` → `web/build/admin.html` (`GET /admin`): `AdminDashboardScreen.svelte`.
  - `web/src/routes/admin/world/+page.svelte` → `web/build/admin/world.html` (`GET /admin/world`): `WorldTimelineScreen.svelte`.
  - `web/src/routes/admin/persona/+page.svelte` → `web/build/admin/persona.html` (`GET /admin/persona?id=<persona_id>`): `AdminPersonaDetailScreen.svelte`.
- `web/embed.go`는 릴리스 빌드에서 위 정적 HTML 경로와 `/threads/{id}`·`/pool/{id}` 폴백을 명시 allowlist로만 서빙하며, `/api/unknown`·`/metrics`·`/prototype/penpal`·`/_app/`는 `404`로 유지한다. 운영 서버(`internal/httpapi/auth.go#GuardAdminPages`)는 비관리자·미로그인 요청의 `/admin`·`/admin/*` HTML 경로에 `404`를 반환하고 API(`/api/admin/*`)는 `401`로 차단한다.
- 내 프로필의 `운영 현황`·`펜팔들의 하루` 메뉴(어드민 전용)와 `OperatorHeader.svelte`의 이동 링크는 전체 새로고침 없이 SvelteKit 클라이언트 라우팅으로 전환한다.

## 실효 가동 상태 배너 (`worldStatus.ts`) <a id="runtime-status"></a>

DB의 `world_scheduler_state` 값(`active`)만 단독으로 표시하면 서버 워커 비활성이나 호출 중지 상태에서 운영자가 실제 가동 여부를 오해할 수 있다. `web/src/lib/domain/worldStatus.ts#describeWorldRuntime` 순수 함수가 아래 우선순위로 단일 배너 상태를 계산한다.

1. `workerEnabled === false`(`HEYAGENT_PAID_FLEX != "1"`): **자동 처리 꺼짐 · 일상 갱신 정지**
2. `paused === true`(`ai_calls_paused`): **AI 실행 일시중지 · 일상 갱신 정지**
3. `limit <= 0 || spent + held >= limit`: **월 예산 한도 도달 · 새 실행 보류**
4. `scheduler === 'awaiting_first_login'`: **첫 로그인 대기 중**
5. `scheduler === 'paused_idle'`: **14일 무접속 휴면 정지**
6. `scheduler === 'active'`이며 위 차단 조건이 없을 때만: **일상 자동 갱신 중**

## 운영 대시보드 (`/admin`) <a id="dashboard"></a>

- **상단 배너**: 실효 가동 상태 배너, `자동 일정` 한국어 라벨(`정상 가동`·`첫 로그인 대기`·`휴면 정지`), `D-14` 남은 일수.
- **비용·KPI·추세**: UTC 월 예산 스택 게이지(사용액·예약 금액), 핵심 지표 4타일(이번 달 실행, 예약 금액, 운영 중인 펜팔, 답장 대기 목록), 최근 7일 실행 횟수 세로 막대 차트(`<progress>` 대신 토큰 기반 막대 사용).
- **목적·사용자별 비용과 답장 대기 목록**: `답장 작성` vs `일상 갱신` vs `답장 테스트` 분리 집계, 사용자별 누적 비용(`[overflow-wrap:anywhere]`), 한국어 상태로 표시되는 답장 대기 목록.
- **AI 사용 기록 (`GET /api/admin/llm-calls`)**: 사용자·펜팔·사유·상태 4종 필터, 상단 캐시 적중·절감액 요약 배지와 함께 한국어 사유·상태 라벨, 캐시 적중·툴 호출·라운드 배지, 관여 사용자(공용 실행은 `공용 · 특정 사용자 없음`), 대상 캐릭터, 모델·오류 코드, 편지·사진 수, 토큰(입력·`cachedContentTokenCount` 기반 캐시 적중률·출력·추론)·비용·지연 시간을 표시하고, 각 항목의 `상세` 토글에서 입력·캐시 절감액, 출력·추론 합계, 툴 콜링 라운드 및 이름 목록(인자 제외), 종료 사유, 티어, 예약액 vs 정산액을 펼쳐 볼 수 있다.
- **우측 운영 설정 패널 (`OperatorControlsPanel.svelte`)**: 일회용 초대(7일)·복구(24시간) 링크 발급 및 복사, 월 예산 한도(USD)·용도별 AI 모델(`편지 답장`, `일상 갱신 (월드 틱)`, `단어 · 표현 풀이`, `작품 검색 · 해설` — `<NativeSelect>`, `modelRoutes` 기반 저장 및 `modelRates` 1M 토큰 Flex 단가 인라인 표시, 선택적 용도는 기본값이 `편지 답장` 모델과 동일)·`AI 실행 일시중지` 저장, 보류 건이 있을 때만 표시되는 보류 중인 답장(`오류 보류`·`예산 보류`) 재시도·포기. `GET /api/admin/world-status`가 `modelRoutes`를 반환하고 `PATCH /api/admin/settings`가 `modelRoutes`를 검증·저장해 `app_settings.model_routes`와 중복 제거된 `allowed_models`에 함께 반영한다.

## 펜팔 관리 (`/admin/world`) <a id="world-view"></a>

- 상단 운영 내비게이션(`OperatorHeader.svelte`)은 **`운영 대시보드`** (`/admin`)와 **`펜팔 관리`** (`/admin/world`) 2탭으로 단순화한다(`/admin/persona`에서도 `펜팔 관리` 탭이 활성 표시).
- **글로벌 헤더·밀도 요약**: 실효 가동 상태 배너, 상태별 인원 수(정상·재시도·오류·정지), `D-14` 휴면 게이지, 다음 일상 갱신 카운트다운, 전체 에피소드 분위기 칩(`평온` / `진전` / `해프닝`).
- **검색 · 필터 · 일괄 하루 갱신 바**: 이름·도시·직업 실시간 검색, 언어(`전체` / `일본어` / `영어`)·상태 필터, 다중 선택 체크박스, `선택 N명 하루 갱신` · `활성 전체 하루 갱신` 액션 바(정지·재시도·오류 상태는 일괄 실행에서 자동 제외, 제한 동시성 및 중단 지원).
- **펜팔 × 7일 일상 일정표**: 중복 카드 그리드, 바닥 상세 패널, 좁은 행별 `빠른 작업` 열을 제거하고 테이블 하나로 통합한다. 체크박스 열을 제외한 행 전체 클릭(또는 키보드·새 탭용 이름 링크)으로 통합 상세(`/admin/persona?id=<persona_id>`)로 이동해 개별 `지금 하루 갱신` / `백오프 해제·재시도` / `정지`·`재개`를 실행한다.

## 펜팔 통합 상세 (`/admin/persona`) <a id="persona-detail"></a>

- 상단 고정 헤더에 `← 목록으로` 링크(`/admin/world`), `이전`/`다음` 캐릭터 이동(54개 칩 벽 제거), 상태·언어·`YAML 오버라이드됨` 배지, `백오프 해제·재시도`, `정지`/`재개`, `지금 하루 갱신` 버튼을 배치하고 내부 2탭으로 전환한다.
- **`일상 · 기억` 탭**:
  - 단기 기억(`오늘의 장면`: `current_status`, `active_goal_note`, `식사`·`출근길`·`일상 단서`) 인라인 편집(`PATCH /api/admin/world/{id}/scene`).
  - 장기 기억(`계절별 연대기`: `season_digests` 최대 4개) 조회·추가·수정·삭제(`PUT /api/admin/world/{id}/seasons`).
  - 단기·중기 회상(`지나온 시간`: `persona_episodes`의 `중요 사건`·`#키워드` 표시) 인라인 수정·삭제(`PATCH`/`DELETE /api/admin/world/{id}/episodes/{seq}`).
  - 추천받은 작품·행사(`persona_events`) 5열 운영 테이블(`분류` / `작품` / `상태` / `출처` / `날짜`, 매체 필터 칩 + 상태 드롭다운, 동일 작품 중복 시 `감상 완료` 우선, `works_catalog`의 `summary`·`eventPeriod` 최대 2줄 보조 표기 및 `웹 검색`/`카탈로그`/`미등록` 출처 구분)과 공용 기억 프라이버시 경계 안내.
- **`페르소나 설정` 탭**:
  - 상단 액션 바(`기본 YAML`/`YAML 오버라이드됨` 배지, `YAML 복사`, `기본값으로 되돌리기`, `편집`/`저장`/`취소`)로 `PUT`/`DELETE /api/admin/personas/{id}/override`를 호출한다.
  - **친밀도 1 · 2 · 3단계 레일**: `1단계 · 첫인사`(기본 상태), `2단계 · 친숙`(4회 왕복 · 7일 경과), `3단계 · 깊은 신뢰`(10회 왕복 · 21일 경과) 3열 카드로 해금 규칙을 시각화하고 2·3단계 속내(`trusted`)를 직접 추가·수정·단계 이동·삭제한다.
  - **편집 가능 레버**: 한 줄 소개(`short_quote`), 방언·지역어(`language_variety`), 말투 결(`voice_register`), 내부 성향 태그 토글 칩(`이모지 적음`, `담백함`, `장난기`, `답장 며칠`, `반말`), 답장 간격·생활 유형·사진 빈도, 관심사·비관심사, 자기소개·동네 이야기, 생활 배경·주변 인물(3~5명), `말투 · 대화 원칙`(공통 안전 원칙 자동 적용 안내 분리 + `대화 원칙 · 거절 스타일`), 대표 예시 편지 3통.
  - **잠금 식별자 · 사진 매니페스트**: `persona_id`, `primary_language`, `avatar_photo_id`, `photo_catalog`는 읽기 전용으로 고정한다.
  - **프롬프트 미리보기 & 한 줄 답장 테스트(드라이런)**: `월드 틱`/`1단계`/`2단계`/`3단계` 전환과 편집 중 실시간 반영·복사를 제공하고, `POST /api/admin/personas/{id}/dry-run`으로 DB에 저장하지 않고 예산 원장(`admin_dry_run`)을 경유해 답장을 시험한다.

## AI 운영 현황 <a id="ai-operations"></a>

관리자 대시보드는 호출 기록 필터와 독립적으로 UTC 오늘과 이번 달의 완료 건수와 성공률을 표시한다.
정산됐더라도 오류, 진단 코드 또는 STOP 이외의 종료 사유가 있으면 실패로 집계한다. 예약과 미전송은 제외한다.
모델별 월간 호출량, 실패율, 정산액, 측정된 응답 시간의 평균과 입력(캐시 포함)·출력·사고 토큰을 표시한다.
Google 검색 잔여 쿼리와 실패한 검색 호출 수를 구분하며 집계 대기 중에는 잔여량을 숨긴다.
월간 오류를 사유별로 집계하고 최근 5건 중 하나를 선택하면 필터를 초기화해 해당 호출 상세로 이동한다.

## API·프라이버시 격리 경계 <a id="api-privacy"></a>

- `GET /api/admin/world-status`는 `workerEnabled`, 캐릭터 공개 메타(`name`, `city`, `country`, `language`, `job`, `zone`), `daily_anchors`(`meal`, `commute`, `detail`), 공용 `persona_episodes`(최신 20건), 공개 `persona_events`(최신 20건, `date`, `workId`, `kind`, `title`, `category`, `summary`, `eventPeriod`, `source`)를 반환한다.
- 개인 편지 본문, 사용자 첨부 사진, 표현 노트, `relationship_memory` 원문, 프로필 `bio`, `persona_events.prompted_by_recommendation`, `reaction_id`, 추천인 신원은 API와 화면에서 제외한다.
- `+7일/+30일/+1년` 시뮬레이션 점프, 개인 편지 테스트 작성 폼, 시안 전용 미사용 지표(`표준 폴백 9%`, `이미지 생성` 런타임 호출, `14일 재연락 Cron`)는 정식 운영 화면에서 제외한다.

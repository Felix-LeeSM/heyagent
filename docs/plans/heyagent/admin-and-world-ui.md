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
- **목적·사용자별 비용과 답장 대기 목록**: `답장 작성` vs `일상 갱신` 분리 집계, 사용자별 누적 비용(`[overflow-wrap:anywhere]`), 한국어 상태로 표시되는 답장 대기 목록.
- **AI 사용 기록 (`GET /api/admin/llm-calls`)**: 사용자·펜팔·사유·상태 4종 필터와 함께 한국어 사유·상태 라벨, 관여 사용자(공용 실행은 `공용 · 특정 사용자 없음`), 대상 캐릭터, 모델·오류 코드, 편지·사진 수, 토큰·비용·지연 시간을 표시한다.
- **우측 운영 설정 패널 (`OperatorControlsPanel.svelte`)**: 일회용 초대(7일)·복구(24시간) 링크 발급 및 복사, 월 예산 한도(USD)·`사용할 AI 모델` 선택(`<NativeSelect>`)·`AI 실행 일시중지` 저장, 보류 건이 있을 때만 표시되는 보류 중인 답장(`오류 보류`·`예산 보류`) 재시도·포기.

## 펜팔들의 하루 (`/admin/world`) <a id="world-view"></a>

- **글로벌 헤더·밀도 요약**: 실효 가동 상태 배너, `D-14` 휴면 게이지, 다음 일상 갱신 카운트다운, 전체 에피소드 분위기 칩(`평온` / `진전` / `해프닝`).
- **펜팔 × 7일 일상 일정표 · 분위기 분포**: 언어(`전체` / `일본어` / `영어`)·상태 필터, 84시간 주기 바, 최근 6회 분위기 스트립, 7일 UTC 예정·현지 완료 슬롯 표(모바일에서는 내부 가로 스크롤로 문서 넘침 방지).
- **캐릭터 선택 그리드와 2단 상세 뷰**: 풍경 SVG 일러스트 히어로 카드(공개 메타·진행 중 목표·84시간 주기·인라인 `정지`/`재개`·`지금 하루 갱신`·`페르소나 상세`), `오늘의 장면`(`current_status`, `daily_anchors`의 `식사`·`출근길`·`일상 단서`, 공개 관람 예정·완료 건수), `지나온 시간` 세로 타임라인(`persona_episodes`), `추천받은 작품·행사`(`persona_events`: `date`, `workId`, 한국어 `kind`).

## 페르소나 설정 (`/admin/persona`) <a id="persona-detail"></a>

- `GET /api/admin/personas/{id}`(운영자 전용, 비관리자 `401`, 미존재 `404`)가 정적 캐릭터 시트 전체를 반환한다(사용자 편지·표현 노트·관계 기억·첨부 사진 미포함).
- 상단 16명 전환 칩과 2단 와이드 레이아웃으로 기본 프로필(내부 성향 메모 포함), 자기소개·동네 이야기, 배경과 일상·주변 인물, 말투와 경계선, 친밀도별 공개 속내(`2·3단계`), 대표 예시 편지 3통, 일상 사진 목록(`photo_catalog`)을 읽기 전용으로 표시한다.

## API·프라이버시 격리 경계 <a id="api-privacy"></a>

- `GET /api/admin/world-status`는 `workerEnabled`, 캐릭터 공개 메타(`name`, `city`, `country`, `language`, `job`, `zone`), `daily_anchors`(`meal`, `commute`, `detail`), 공용 `persona_episodes`, 공개 `persona_events`(`date`, `workId`, `kind`)를 반환한다.
- 개인 편지 본문, 사용자 첨부 사진, 표현 노트, `relationship_memory` 원문, 프로필 `bio`, `persona_events.prompted_by_recommendation`, `reaction_id`, 추천인 신원은 API와 화면에서 제외한다.
- `+7일/+30일/+1년` 시뮬레이션 점프, 개인 편지 테스트 작성 폼, 시안 전용 미사용 지표(`표준 폴백 9%`, `이미지 생성` 런타임 호출, `14일 재연락 Cron`)는 정식 운영 화면에서 제외한다.

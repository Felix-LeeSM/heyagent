---
type: Plan
title: heyagent 운영 대시보드·월드 뷰 UI 설계
description: 데스크톱 와이드 운영 대시보드(/admin)와 독립 월드 모델 화면(/admin/world, 펜팔들의 하루)의 분리 구조, 실효 가동 상태 배너, 16인×7일 타임라인·사건 밀도 보드, 프라이버시 격리 경계.
tags: [plan, heyagent, admin, world, ui]
status: draft
---

# 운영 대시보드·월드 뷰 UI 설계 <a id="admin-and-world-ui"></a>

일반 사용자 화면(10개 화면과 바텀시트 3종)은 `.desk-stage > .phone-frame` 모바일 프레임(`390×820`) 안에서 렌더링하고, 운영자 전용 화면(`/admin`·`/admin/world`)은 `max-w-6xl` 데스크톱 와이드 레이아웃으로 분리해 `360px`·`320px/150%`에서는 단일 컬럼으로 접히고 `1280px` 이상에서는 다단 대시보드로 표시한다.

## 라우트와 정적 임베드 <a id="routes"></a>

- `web/src/routes/admin/+page.svelte` → `web/build/admin.html` (`GET /admin`): 세션에서 `account.admin`을 확인한 뒤 `web/src/lib/components/Admin.svelte`를 마운트한다.
- `web/src/routes/admin/world/+page.svelte` → `web/build/admin/world.html` (`GET /admin/world`): 세션에서 `account.admin`을 확인한 뒤 `web/src/lib/components/WorldView.svelte`를 마운트한다.
- `web/embed.go`는 릴리스 빌드에서 `GET /`, `GET /admin`, `GET /admin/world`를 직접 서빙한다. 비관리자나 비로그인 사용자는 안내 화면과 홈 링크만 보며 API(`/api/admin/*`)는 동일하게 `401`로 차단된다.
- 우편함 상단 헤더의 `관리` 버튼과 내 프로필의 `운영 현황`·`펜팔들의 하루` 메뉴는 같은 컴포넌트를 `.phone-frame` 바깥 와이드 레이아웃으로 전환해 연다.

## 실효 가동 상태 배너 (`worldStatus.ts`) <a id="runtime-status"></a>

DB의 `world_scheduler_state` 값(`active`)만 단독으로 표시하면 서버 워커 비활성이나 호출 중지 상태에서 운영자가 실제 가동 여부를 오해할 수 있다. `web/src/lib/domain/worldStatus.ts#describeWorldRuntime` 순수 함수가 아래 우선순위로 단일 배너 상태를 계산한다.

1. `workerEnabled === false`(`HEYAGENT_PAID_FLEX != "1"`): **워커 비활성 · 자동 진행 정지**
2. `paused === true`(`ai_calls_paused`): **호출 중지 · 자동 진행 정지**
3. `limit <= 0 || spent + held >= limit`: **예산 보류 · 예약 보류**
4. `scheduler === 'awaiting_first_login'`: **첫 로그인 대기**
5. `scheduler === 'paused_idle'`: **14일 무접속 휴면 정지**
6. `scheduler === 'active'`이며 위 차단 조건이 없을 때만: **자동 진행 중**

## 운영 대시보드 (`/admin`) <a id="dashboard"></a>

- **상단 배너**: 실효 가동 상태 배너, `D-14` 남은 일수, `펜팔들의 하루 열기` 이동 버튼.
- **비용·KPI·추세**: UTC 월 예산 스택 게이지(사용액·예약액), 핵심 지표 4타일(월 호출 수, 예약·미확정 비용, 활성 월드, 답장 작업 큐), 최근 7일 세로 막대 차트( `<progress>` 대신 토큰 기반 막대 사용).
- **목적·사용자별 비용과 작업 큐**: `답장 생성(reply)` vs `공용 월드 틱(world_tick)` 분리 집계, 사용자별 누적 비용(`[overflow-wrap:anywhere]`), 답장 작업 상태 목록.
- **호출 감사 로그 (`GET /api/admin/llm-calls`)**: 사용자·펜팔·사유·상태 4종 필터와 함께 시각, 사유, 관여 사용자(공용 틱은 `공용 · 유저 무관`), 대상 캐릭터, 모델·오류 코드, 편지·사진 수, 토큰·비용·지연 시간을 표시한다.
- **우측 운영 설정 패널 (`Controls.svelte`)**: 일회용 초대(24시간)·복구(15분) 링크 발급, 월 예산(USD)·허용 모델·`유료 호출 중지` 저장, 보류 답장(`failed_hold`·`budget_hold`) 재시도·포기.

## 펜팔들의 하루 (`/admin/world`) <a id="world-view"></a>

- **글로벌 헤더·밀도 요약**: 실효 가동 상태 배너, `D-14` 휴면 게이지, 다음 예정 틱 카운트다운, 전체 에피소드 밀도 칩(`평온` / `진전` / `해프닝`).
- **16인 × 7일 타임라인·사건 밀도 보드**: 언어(`전체` / `일본어` / `영어`)·상태 필터, 84시간 주기 바, 최근 6틱 밀도 스트립, 7일 UTC 예정·현지 완료 슬롯 표(모바일에서는 내부 가로 스크롤로 문서 넘침 방지).
- **캐릭터 선택 그리드와 2단 상세 뷰**: 풍경 SVG 일러스트 히어로 카드(공개 메타·진행 중 목표·84시간 주기·인라인 `정지`/`재개`·`1회 실행`), `오늘의 장면`(`current_status`, `daily_anchors`의 `식사`·`출근길`·`일상 단서`, 공개 관람 예정·완료 건수), `지나온 시간` 세로 타임라인(`persona_episodes`), 공개 카탈로그 사건(`persona_events`: `date`, `workId`, `kind`).

## API·프라이버시 격리 경계 <a id="api-privacy"></a>

- `GET /api/admin/world-status`는 `workerEnabled`, 캐릭터 공개 메타(`name`, `city`, `country`, `language`, `job`, `zone`), `daily_anchors`(`meal`, `commute`, `detail`), 공용 `persona_episodes`, 공개 `persona_events`(`date`, `workId`, `kind`)를 반환한다.
- 개인 편지 본문, 사용자 첨부 사진, 표현 노트, `relationship_memory` 원문, 프로필 `bio`, `persona_events.prompted_by_recommendation`, `reaction_id`, 추천인 신원은 API와 화면에서 제외한다.
- `+7일/+30일/+1년` 시뮬레이션 점프, 개인 편지 테스트 작성 폼, 시안 전용 미사용 지표(`표준 폴백 9%`, `이미지 생성` 런타임 호출, `14일 재연락 Cron`)는 정식 운영 화면에서 제외한다.

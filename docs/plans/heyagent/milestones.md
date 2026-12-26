---
type: Plan
title: heyagent 마일스톤과 검증 기준
description: M0 대표 6인 실험부터 M1 기반 전환, M2 인증·예산, M3 왕복·16인 확장·UI 전환, M4 운영·배포, M5 시안 정합성·리뷰 게이트 복구까지 PR 단위 작업과 verify 명령.
tags: [plan, heyagent, milestones, verification]
status: draft
---

# 마일스톤과 검증 기준 <a id="milestones"></a>

`M0`은 로컬 시안 실험 단계이고, `M1~M5`는 GitHub 마일스톤과 1:1로 대응하는 프로덕션 구현 단계다. 각 항목은 원칙적으로 PR 1개(변경 10파일·500줄 이내, 초기 스캐폴드·시안 자산 승격·16인 YAML 시트 일괄 추가처럼 불가피한 경우 PR 본문에 `Size exception:` 명시)로 쪼개며, 모든 PR은 서브에이전트 리뷰 게이트와 아래 `verify` 명령을 통과해야 머지한다.

## M0. 대표 6인 월드·단일 호출 프롬프트 실험 (로컬 검증) <a id="m0"></a>

1. 대표 6인(`haruka`, `ren`, `kenji`, `sam`, `claire`, `noah`)을 [새 캐릭터 템플릿](../persona-template.md) 형식(`base`/`trusted` 2단계 공개 + `boundaries` + 대표 예시 편지 3통 전문)으로 작성하고 소규모 공개 작품 카탈로그(영화·책·음반·전시 15~20건)를 준비한다 → verify: 캐릭터 YAML 로더 단위 테스트로 6인 파싱·`author_notes` 제외·1단계 경계와 예시의 비공개 표식 부재·필수 필드 검증 통과
2. 로컬 Qwen3.5-9B 환경에서 ① **하이브리드 월드 틱 프롬프트**(코드 밀도 주사위·불변 경계 → 전 필드 한국어 공용 에피소드·`photo_tag` allowlist·한 줄 근황 JSON 생성, 연속 12틱 시뮬레이션 시 설정 붕괴·무한 반복 억제 확인)와 ② **~10K 답장 단일 호출 컨텍스트**(`reply_paragraphs` 2차원 문단·문장 배열, `correction_note`, `nuance_note`, `recommended_work_ids`, `memory_patch`, 한국어 혼용 입력 대응, 활성 카탈로그 통주입)를 실행해 4조건 합성 편지(평범한 날·약속 기한 경과·30일 공백·사용자 사실 정정·어학 숙련도 `기초` vs `모국어`)를 비교한다 → verify: 같은 언어 3인 블라인드 말투 구별 성공, 12틱 연속 월드 진행 시 직업·거주지 불변 유지, A 추천 작품의 B 공유 시 추천인 정보 유출 0건 확인

## M1. 저장소 전환·데이터 계층·순수 코어 (PR 1~3) <a id="m1"></a>

1. 로컬 Git 제외 경로(`/web/src/routes/prototype/penpal/`)의 시안 컴포넌트·스타일·아바타 에셋을 보존·정리하고, 루트 `AGENTS.md`·`internal/AGENTS.md`·`.github/AGENTS.md`·`prototype/AGENTS.md`·`.agents/skills/pr-review/SKILL.md`·`cmd/doclint`의 규칙을 `heyagent` 계약으로 일괄 전환한다 → verify: `bash scripts/ci/docs.sh && go test -race ./cmd/doclint/...`
2. `cmd/heyagent` 엔트리포인트와 `internal/db` 내장 SQL 마이그레이션(`pg_advisory_xact_lock` 적용: 계정·프로필·인증 코드·패스키·세션·스레드·편지[`paragraphs` JSONB, `scheduled_write_at`/`actual_written_at`]·`letter_photos`·`object_deletions`·표현 노트·공용 월드 상태[백오프·`pending_catchup`·`lease_generation` 포함]/에피소드·공용 일정/사건[중복 방지 제약]·관계 기억·답장 작업 큐[`budget_hold`/`failed_hold`/`abandoned`, `lease_generation`]·`purpose`/`trigger_reason`/`involved_user_id` 예산 감사 원장·`ai_calls_paused`/`world_scheduler_state`(`awaiting_first_login` 포함)·알림 테이블)을 #4에서 구현한다 → verify: `go test -race ./internal/db/...` (실제 Postgres `HEYAGENT_TEST_DSN` 대상 빈 DB·기존 DB 순방향 마이그레이션, 동시 실행과 제약 조건 검증). Day 0 `initial_world_state` 멱등 시더와 합성 16인 오프셋 검증은 #5의 캐릭터 로더 이후 #6에서 진행한다.
3. 순수 코어 패키지 `internal/persona`, `internal/world`, `internal/memory`, `internal/letters`, `internal/photos`(문단·문장 1-based 분할·2,000자/6,000자 및 사진 4장 시간순 첫 초과 묶음 종료·이력 0회까지 축소·미열람 12K 분할·읽은 묶음 고정·월드 4K 검사·추천 2건/관람 대기 3건 제한·고정 위상 `idx × 5.25h mod 84h` 및 변화 밀도 주사위·Day 0 `awaiting_first_login` 및 14일 무접속 `>=` 휴면/캐릭터별 `pending_catchup` 복귀 판정·`scheduled_write_at`/`actual_written_at`/`deliver_at` 산식·공용 관람 만기 정산·활성 `facts` 30개 상한 및 순번 단조 갱신·`shared_moments` 3통 휴지기·`tone_stage` 상한·응답 JSON 부분 실패 격리·사진 EXIF 제거/리사이즈·3종 열람 권한 판정)를 구현한다 → verify: `bash scripts/ci/go.sh` (`.golangci.yml` `pure-core` 린트 + 테이블 기반 단위 테스트 통과)

별도 인프라 작업으로 [M1 CI/CD](ci-cd.md#scope)를 진행한다. `scripts/ci/all.sh`와 `scripts/image.sh "$(git rev-parse HEAD)"`로 웹 내장·Kustomize 기본 구성·ARM64 빌드를 확인한다. 운영 전환은 [발행 권한](ci-cd.md#permissions)과 [첫 배포 조건](ci-cd.md#rollout)을 충족한 뒤 수동으로 진행한다. 실제 DB를 연결하는 PR에서 마이그레이션과 직전 앱 호환성을 먼저 검증한다.

## M2. 인증·내 프로필·예산 원장 (PR 4~5) <a id="m2"></a>

1. 운영자 부트스트랩, 1회용 초대 코드·복구 코드(코드 경로·쿼리 금지·POST 본문 미리보기 비소모·Passkey 등록 완료 시 원자적 소비), WebAuthn Passkey 등록·로그인(`RPID = heyagent.makana.cc`), `HttpOnly` 세션 쿠키·`Origin` 검증·로그아웃 `Clear-Site-Data`, 내 프로필 조회·수정 API, Admin 권한 미들웨어를 구현한다 → verify: `go test -race ./internal/auth/... ./internal/httpapi/... -run 'TestAuth|TestInvite|TestRecovery|TestProfile|TestAdminGuard'`
2. `internal/budget` 및 스토어(모델 단가표, 미등록 모델 거부, `reply`[멀티모달 사진 토큰 가산 포함]·`world_tick` 목적 및 `trigger_reason`·`involved_user_id`·`persona_id`·`latency_ms`·`error_code` 감사 기록, 최대 토큰 사전 원자적 예약·정산·고아 예약 보수적 정산·월 예산 `0` 킬스위치·예산 상향/월초 리셋/정산·해제/`ai_calls_paused` 해제 시 `budget_hold` 자동 재개)와 `httptest` 가짜 서버 기반 `internal/genai/gemini` 멀티모달 Flex 클라이언트를 구현한다 → verify: `go test -race ./internal/budget/... ./internal/genai/gemini/...` (배리어 동시성 테스트에서 월 예산 초과 예약 0건, `world_tick_manual` 등 사유·관여 유저 기록 및 정산·해제 후 미열람 사진 4장 중 2장만 12K에 들어가는 작업의 `budget_hold` 자동 재개 검증)

## M3. 월드 틱·답장 워커·16인 전면 제작·정식 UI 전환 (PR 6~10) <a id="m3"></a>

1. `internal/world/worker`(주 2회 고정 위상 분산 월드 틱, `lease_generation` 펜싱, 3회 백오프 및 이월 시 `pending_catchup` 해제, Day 0 `awaiting_first_login` 첫 로그인 시 `next_tick_at` 재기준화·14일 무접속 `>=` 휴면·캐릭터별 `pending_catchup` 순차 복귀, 캐릭터 행 락 관람 정산, 복귀 시 이전 재시도 상태 정리, 사용자 테이블 무참조 격리)와 `internal/letters/worker`(관계당 미완료 작업 단일 직렬화, `lease_generation` 펜싱, `actual_written_at` 기준 재시도 미래 사건 차단, 수동 `paused`/예산 보호 시 선행 `catchup_once` 건너뛰고 직전 상태로 답장 진행, `6,000자 AND 사진 4장` 발신 순서 보존 병합·12K 분할 후 확정 묶음에만 `read_at` 기록, `failed_hold` 분리, `deliver_at` 단일 트랜잭션 공개·기억 반영·알림 생성), `object_deletions` 고아 사진 정리 워커 및 우편함·펜팔 풀·상대 프로필·편지 스레드·사진 업로드 포함 전송 HTTP API를 구현한다 → verify: `go test -race ./internal/world/... ./internal/letters/... ./internal/photos/... ./internal/httpapi/... -run 'TestWorldTick|TestIdlePauseAndCatchup|TestFirstLoginRebase|TestCatchupFailureRollover|TestIdleRetryReset|TestOverdueCatchupRetry|TestIdleGapBeforePoll|TestReplyWorker|TestBatchOrderPreserved|TestContext12KCapSplit|TestSplitReadAtUnset|TestFrozenReadBatch|TestNoteOwnership|TestRecommendationLimits|TestWorldInputLimit|TestHistoryToZero|TestUploadCrash|TestRetryNoFutureLeak|TestLeaseGenerationFencing|TestFailedHoldUnblock|TestDelivery|TestSharedRecommendationIsolation|TestOwnerMail|TestLetterPhotoUpload|TestObjectDeletionQueue'`
2. **일본어 8인 제작 PR**: 일본어 8인 정적 YAML 시트, 대표 예시 편지 24통을 작성하고, 에이전트 `image-generator`(Nano Banana)로 GlobalPenfriends 기준(평범한 얼굴·페르소나 반영 일상 구도 분산·`400×400px` 아바타 8장 + `<=800px` 일상 스냅샷 16장)에 맞춰 전원 새로 생성·다운샘플링한 뒤 OCI 버킷 동기화 스크립트(`scripts/sync-persona-photos.sh`)와 로더·필터 테스트를 추가한다 → verify: `go test -race ./internal/persona/... ./personas ./internal/photos/objectstore -run 'TestLoadJapanesePersonas|TestPhotoCatalogAssets'`
3. **영어 8인 제작 PR**: 영어 8인 정적 YAML 시트, 대표 예시 편지 24통을 작성하고, 동일한 Nano Banana 평범한 일상·저해상도 기준(`400×400px` 아바타 8장 + `<=800px` 일상 스냅샷 16장)으로 전원 새로 생성·다운샘플링해 전체 16인(`JP 8 : EN 8`, 각 성비 4:4) 풀을 완성한다 → verify: `go test -race ./internal/persona/... ./personas ./internal/photos/objectstore -run 'TestLoadAllPersonas|TestTraitFilterCoverage|TestPhotoCatalogAssets'` (언어별 모든 단일 성향 필터 2명 이상 매칭 확인)
4. SvelteKit 정식 라우트(랜딩, 로그인·초대 가입[AI 펜팔 고지 포함], 우편함[언어 필터 제거·0통 빈 상태 `펜팔 찾기` 유도], 펜팔 찾기·성향 필터 시트, 상대 프로필[가짜 활동 지표·`가벼운 인사` 제거], 편지함[문단 보존 렌더링·문장 앞 점 `•` 노트·현지 시각 토글·사진 라이트박스], 편지 쓰기 바텀시트[2,000자 카운터·브라우저 EXIF 회전/1000px 리사이즈 0~2장 사진 첨부])를 실제 API와 연결하고 `slowmail` 표기를 `heyagent`로 교체한다 → verify: `pnpm -C web check && pnpm -C web lint && pnpm -C web test && pnpm -C web build`
5. 예산 원장이 연결된 개발·스테이징 환경에서 유료 Gemini 저가 후보 모델들을 동일 4조건·16인 샘플(사용자 첨부 사진 멀티모달 포함)로 실측 비교해 기본 운영 모델을 확정한다 → verify: 미래 사건 노출·타 관계 혼입·정정 전 사실 재사용·중복 배달 각 0건 및 배달 편지당 평균 비용 산출 기록

## M4. 보조 화면·OCI 사진 프록시·Admin 제어·배포 (PR 11~12) <a id="m4"></a>

1. 표현 노트 상세 시트 저장·보관함 화면, 내 프로필·수정 화면(어학 숙련도 3단계·관심사 편집), 알림함 화면, OCI Object Storage(`heyagent-photos`) 기반 3종 권한 사진 프록시(`GET /api/photos/{id}?size=thumb|full`, `ETag`/`304`), **Admin 관측·감사·수동 제어 화면**([Admin 설계](architecture.md#admin-observability): 예산·목적/유저별 비용, 사유·관여 유저·캐릭터 필터 LLM 호출 감사 로그, 14일 휴면 카운트다운·향후 7일 틱 타임라인·16인 진행률/밀도 분포 스트립·공용 에피소드 보드, 초대·복구 코드 발급/예산 변경/`failed_hold` 재시도·포기/월드 틱 수동 실행·일시정지 4종 제어와 `world_tick_manual` 감사 표시; 편지·기억 본문·사용자 첨부 사진 미포함)을 연결하고 전체 UI 게이트를 검증한다 → verify: `bash scripts/ci/all.sh` 및 Playwright 360px(200자 무공백 오버플로 0)·320px(글자 크기 150% 레이아웃 유지) 테스트 통과
2. 비공개 운영 PR로 공유 PostgreSQL 17의 전용 논리 DB·역할, 서비스 간 교차 접속 거부와 제한된 네트워크 정책, 사진 동기화, 공유 Traefik과 Alloy 연동을 확인한다. HTTPS 상태와 Grafana 로그에서 카나리 문자열 누출 0건을 검증한다.

## M5. 시안 정합성 복구·와이드 운영/월드 분리·시각 리뷰 게이트 규격화 <a id="m5"></a>

`M1~M4` 기능 구현 완료 판정 이후 원본 시안(`/prototype/penpal`, `/prototype/penpal/world`)과 대조해 확인된 CSS 레이어 결함, UI·애니메이션 누락, 512px 폭 운영 화면 과밀, 이슈 분해 및 독립 리뷰 게이트 공백을 복구한다.

1. 마일스톤·이슈 분해 규격화(`docs/architecture/agent-workflow.md#milestone-and-issue-decomposition`), 워크트리 시안 자동 복사(`scripts/worktree.sh`), CSS `@layer base`/`@layer components` 복구 및 비계층 리셋 차단(`scripts/ci/tailwind.sh`), `web/` 변경 PR의 `UI Verification:` 리뷰 게이트(`scripts/ci/review_gate.py`, `.agents/skills/pr-review/SKILL.md`), CI 브라우저 실행(`scripts/ci/browser.sh`, `scripts/ci/passkey-smoke.sh`) 연결 → verify: `scripts/ci/all.sh && scripts/ci/passkey-smoke.sh`
2. 공통 모바일 폰 프레임 셸, 290ms 슬라이드 하단 내비게이션, 방향성 탭 전환, 전역 `ToastLayer` 토스트, 캐릭터별 이니셜·톤 아바타 폴백, 랜딩·로그인·엽서형 우편함·독립 알림함 복원 및 `GET /api/inbox`·`PUT /api/notifications/read-all` 확장 → verify: `go test -race ./internal/httpapi/... && scripts/ci/web.sh && scripts/ci/browser.sh`
3. 인물 중심 펜팔 찾기(`P1`/`P2`), 다중 성향 슬라이드 시트, 독립 상대 프로필 화면 복원 및 `GET /api/people` 공개 시트 필드 확장 → verify: `go test -race ./internal/httpapi/... && scripts/ci/web.sh && scripts/ci/browser.sh`
4. 편지함 `.pp-letter-font` 고딕 타이포, `BottomSheet.svelte` 기반 편지 작성·표현 노트 슬라이드 시트, 원문 문맥 포함 표현 노트 보관함, 시안 기반 내 프로필/수정 화면 복원 및 `GET /api/notes` 확장 → verify: `go test -race ./internal/httpapi/... && scripts/ci/web.sh && scripts/ci/browser.sh && scripts/ci/passkey-smoke.sh`
5. 데스크톱 와이드(`max-w-6xl`) 운영 대시보드(`/admin`)와 독립 월드 모델 화면(`/admin/world`, `펜팔들의 하루`) 분리, 실효 가동 상태 배너, 16인×7일 타임라인·사건 밀도 보드, `workerEnabled`·`daily_anchors`·공용 `events` API 확장 및 정적 HTML 라우팅(`web/embed.go`) → verify: `go test -race ./internal/httpapi/... && go test -race -tags release ./web ./cmd/heyagent && scripts/ci/all.sh && scripts/ci/passkey-smoke.sh`
6. 계산 스타일·애니메이션·`prefers-reduced-motion`·아바타 `404` 폴백·1280px 와이드 Admin/월드 가독성 E2E 회귀 검증 완성 및 `prototype/index.html` 재생성 → verify: `scripts/ci/all.sh && scripts/ci/passkey-smoke.sh`

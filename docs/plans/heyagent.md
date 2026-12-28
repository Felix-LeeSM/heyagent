---
type: Plan
title: heyagent POC 계획
description: 비동기 AI 펜팔 웹앱 heyagent의 확정 결정 요약과 하위 계획 문서(목표·범위·UI, 캐릭터·세계선·기억, 아키텍처·배달·예산, 마일스톤, 운영·장애 대응·완료 조건) 목차.
tags: [plan, heyagent, poc]
status: draft
---

# heyagent POC 계획

`heyagent.makana.cc`에서 운영자와 소수 지인(약 5명)이 AI 펜팔과 일본어·영어로 반나절에서 며칠 간격의 편지를 주고받는 비동기 펜팔 웹앱 POC 스펙과 구현 순서다. 정적 UI 시안(`/prototype/penpal`)과 로컬 월드 시안(`/prototype/penpal/world`)에서 확인한 화면·세계선 실험을 바탕으로, 과잉 규칙과 미확정 선택지를 걷어내고 바로 구현 PR을 열 수 있는 결정으로 고정했다.

## 핵심 확정 사항 요약 <a id="goals"></a>

- **런타임·도메인·저장소**: 서비스 도메인은 `heyagent.makana.cc`(WebAuthn `RPID` 동일)로 둔다. 단일 Go 바이너리(`cmd/heyagent`)가 HTTP API, 답장·배달·월드 틱 워커, SvelteKit 정적 빌드(`web/build`)를 함께 서빙하고, 단일 Postgres·OCI Object Storage(`ap-osaka-1`, 캐릭터 정적 사진 및 사용자 편지 첨부 사진)·공유 Traefik·Alloy 관측 구성을 그대로 쓴다.
- **제품·UI·프라이버시 경계** <a id="product-ui"></a>: 시안의 고유 화면 11개와 바텀시트 2종을 정식 라우트로 전환하되 우편함 언어 필터, 가짜 실시간 활동 지표(`12분 전 활동 · 답장률 94%`), `[가벼운 인사]`, 사용자 노출 실패 버튼(`[재시도]/[건너뛰기]`)은 제거하고, 편지 작성 시트의 **사용자 사진 첨부(0~2장, EXIF 제거·OCI 저장·답장 비전 입력)**는 정식 기능으로 구현한다. 랜딩·가입 화면에 AI 펜팔임을 명시하고 일반 화면에는 내부 모델·티어·저장소·원시 오류 코드(`E_*`)를 노출하지 않는다. Admin 화면은 편지·노트·기억 본문과 사용자 첨부 사진을 노출하지 않되 모든 LLM 호출의 **발생 사유·관여 사용자·대상 캐릭터·토큰/비용**, **16인 월드 틱 진행·스케줄 시각화**, **최소 운영 조작(초대·복구 코드 발급, 예산 변경, 멈춘 작업 재시도/포기, 월드 틱 수동 제어)**을 제공한다. 서버 로그(Loki)에는 사용자명·핸들, 초대·복구 코드, 세션·Passkey 인증값, 편지 본문, 표현 노트, 기억·설정 원문, 사진 키, 디코딩 이미지를 남기지 않고 ID·사유 코드·오류 코드만 기록한다.
- **16인 캐릭터 풀 (`JP 8 : EN 8`) 및 Nano Banana 전면 제작**: M0 로컬 실험은 대표 6인으로 먼저 검증하고, M3 정식 오픈 전에 기존 두 시안의 고유 9명과 신규 7명을 합친 **16인(언어별 8명, 각 성비 4:4)** 풀을 완비한다. 기존 시안 6인을 포함한 **16인 전원 프로필 아바타(16장)와 캐릭터별 일상 스냅샷(각 2장, 총 32장)**을 에이전트가 `image-generator`(Nano Banana)로 새로 생성하되, 실제 펜팔 사이트(GlobalPenfriends) 일반 사용자 사진처럼 **평범한 얼굴·페르소나가 드러나는 다양한 일상 구도·과도하지 않은 해상도(아바타 `400×400px`·스냅샷 `800px` 이하)**로 맞춰 OCI 버킷에 동기화한다.
- **주기적 하이브리드 월드 틱 + 다중 사용자 공용 추천**: 코드가 불변 설정 경계·현지 계절·사건 밀도 주사위·고정 분산 위상(`idx × 5.25h mod 84h`)을 관리하고, 주 2회 백그라운드 월드 LLM(예산 원장 경유, 월 ~\$0.25)이 16인의 생활 에피소드·일상 단서·운영 월드 화면용 한 줄 근황을 갱신한다(서비스 전체 14일 무접속 시 자동 일시정지, 복귀 시 편지 대상 캐릭터 우선 1회 요약 후 나머지 순차 복귀). 사용자 A가 공개 카탈로그(`work_id`) 작품을 추천해 캐릭터가 관람하면 B에게도 “누군가 추천해 줘서 봤다”는 경험과 감상이 공유되되 추천인 신원·사연은 격리된다.
- **단일 상한(`~10,000토큰`) 컨텍스트·문단 보존 JSON**: 5칸 토큰 칸막이, 사전 키워드 NLU, `open_details`, `4×4 공개×의향`을 폐기한다. 캐릭터 시트는 **2단계 공개(`base` / `trusted`) + 자연어 경계(`boundaries`) + 예시 편지 3통 전문**으로 단순화하고(`NaturalText`는 정적 캐릭터 YAML에만 사용), 매 답장 호출에 시트·예시 전문·공용 월드 상태·공개 카탈로그 요약·내 프로필(어학 숙련도 3단계 포함)·관계 기억 전체·최근 5~8회 왕복(12K 초과 시 0회까지 축소)·사용자 첨부 사진(있을 때)을 통째로 넣어 단일 JSON 응답(문단×문장 2차원 배열 `reply_paragraphs` + 내 편지 교정 `0~1개` + 답장 어감 `0~1개` + 추천 `work_id` + `memory_patch`)을 받는다.

- **데이터 보존**: [스키마 적용](heyagent/architecture.md#data-model)은 별도 명령으로 수행한다. 공유 PostgreSQL 17에서 전용 논리 DB와 역할을 사용한다. 서버 장애와 볼륨 손실의 영향은 함께 쓰는 서비스에 미친다. 영속 볼륨이 유일한 DB 사본이다. 유실된 계정·편지·기억은 되살릴 수 없다. [장애 대응](heyagent/ops-and-dod.md#incidents)에 따라 배포 실패 시 호환되는 앱만 교체한다.

## 하위 계획 문서 목차

1. [heyagent 목표·범위·확정 결정](heyagent/goals-and-scope.md) — 검증 가설, POC 포함·제외 범위, 화면·입력(2,000자)·사용자 사진 첨부·하이브리드 월드 틱·한국어 혼용·내 프로필·표현 노트·프라이버시 영역별 확정 결정 표.
2. [heyagent 캐릭터·세계선·기억 설계](heyagent/persona-and-memory.md) — 16인(`JP 8 : EN 8`) 배치표, GlobalPenfriends 참고 Nano Banana 전원 재생성 기준, 주 2회 하이브리드 월드 틱 JSON 계약과 공개 카탈로그 공용 추천, 관계 기억, 10K 단일 호출 컨텍스트와 `reply_paragraphs` 출력 스키마.
3. [heyagent 아키텍처·배달·예산 파이프라인](heyagent/architecture.md) — 런타임 구성과 Go 패키지 맵, 저장 데이터와 불변식(`budget_hold`/`failed_hold`/`abandoned`, 캐릭터 행 락), Day 0 시딩·배달 시각 공식·은닉 재시도, 멀티모달 예산 원장, OCI 사진 프록시, Admin 관측·수동 제어.
4. [heyagent 운영 대시보드·월드 뷰 UI 설계](heyagent/admin-and-world-ui.md) — 데스크톱 와이드 `/admin` 대시보드, 독립 `/admin/world`(`펜팔들의 하루`), 실효 가동 상태 배너, 16인×7일 타임라인·사건 밀도 보드.
5. <a id="milestones"></a>[heyagent 마일스톤과 검증 기준](heyagent/milestones.md) — M0 대표 6인 실험부터 M1 기반 전환, M2 인증·예산, M3 워커·JP/EN 16인 제작(PR 분할)·UI 전환, M4 사진·Admin·배포까지 PR 단위 작업과 `verify` 명령.
6. [heyagent 운영·완료 조건·남은 확인 사항](heyagent/ops-and-dod.md) — 장애 상황별 대응 표, 정량 완료 조건(DoD), 구현 중 실측으로 확정할 항목.

7. [CI/CD 계획](heyagent/ci-cd.md#scope) — M1에서 안내 화면을 내장한 ARM64 이미지를 검증하고, 운영 보호 조건을 갖춘 후에 수동 발행한다. 배포는 비공개 운영 저장소에서 별도로 진행한다.

## 보조 설계·템플릿 문서

- [heyagent 월드 엔진](heyagent-world.md) — 로컬 월드 시안(`/prototype/penpal/world`) 현황, 코드 씨앗과 주 2회 월드 LLM의 역할 분리, 고정 위상 분산·휴면 복귀 예제와 검증 장면.
- [heyagent Character Template](persona-template.md) — 캐릭터 1명당 하나씩 작성하는 정적 YAML 시트 템플릿(`ja|en`, `schedule_profile`, `photo_cadence`, `initial_world_state`, `base`/`trusted`, `boundaries`, 예시 편지 3통, Nano Banana `visual_brief`·사진 카탈로그).
- [heyagent 자연어 값 설계](../architecture/persona-text.md) — 정적 캐릭터 YAML의 다국어 산문을 검증하는 `NaturalText` 계약과 런타임 일반 문자열 경계.

---
type: Project
title: Hey Agent
description: 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔 프로젝트.
tags: [heyagent]
---

# Hey Agent

“오늘은 어땠어?” 일본어나 영어로 AI 펜팔에게 말을 건네면 시간이 지나 편지로 답장이 옵니다. 대화를 이어 가며 자연스러운 표현을 배웁니다.

## 구현 상태

초대·복구 링크와 패스키, 일본어·영어 펜팔 16명, 우편함, 사진 첨부와 표현 노트, 프로필·알림, 관리자 비용 감사와 작업 제어를 구현했습니다. 답장 생성과 배달은 별도 작업으로 처리합니다. 새 DB에서는 유료 호출이 정지된 상태로 시작합니다.

실제 사진 제작, 유료 모델 비교와 운영 환경 검증은 [출시 전 확인 사항](docs/plans/heyagent/ops-and-dod.md#open-questions)에 따라 진행합니다. 이 저장소에서 이미지를 발행해도 서비스는 배포되지 않습니다.

## 로컬 검증

Docker, Ruby, Python 3, jq와 mise를 준비합니다. 아래 검사는 임시 PostgreSQL과 합성 데이터로 실행할 수 있습니다. 외부 API 키는 필요 없습니다.

```bash
mise install
mise exec -- scripts/ci/all.sh
```

브라우저 검사는 위 명령으로 웹 빌드를 만든 뒤 실행합니다. Python Playwright와 Chromium이 필요합니다. 로컬 Chrome을 쓰려면 `PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH`에 실행 파일의 절대 경로를 지정합니다. 5173과 8080 포트가 비어 있어야 합니다.

```bash
python3 tests/browser_layout_test.py
mise exec -- scripts/ci/passkey-smoke.sh
```

두 번째 명령은 임시 DB와 가상 인증기를 사용해 두 계정의 가입, 복구 기기 등록, 발신과 계정 격리를 확인합니다. 종료하면 임시 DB가 삭제됩니다. 실제 답장 품질이나 운영 로그 수집은 이 검사에 포함되지 않습니다.

## 개발 서버

1. 별도의 개발용 PostgreSQL을 준비하고 API 터미널에만 `HEYAGENT_DATABASE_URL`과 `HEYAGENT_LOCAL_AUTH=1`을 설정합니다. `mise exec -- go run ./cmd/heyagent migrate`로 스키마를 적용합니다.
2. 첫 관리자 등록에는 [인증 서버 안내](docs/plans/heyagent/goals-and-scope.md#goals)에 따라 임시로 `HEYAGENT_BOOTSTRAP_CODE`를 설정하고 `mise exec -- go run ./cmd/heyagent bootstrap`을 한 번 실행합니다. 실행 후 환경에서 코드를 지웁니다.
3. `mise run api`와 `mise run web`을 별도 터미널에서 실행합니다. 개발 UI는 `http://localhost:5173`을 사용합니다. 가입 링크는 주소 끝에 `#code=…`를 붙입니다. 코드를 이슈나 로그에 남기지 마세요.
4. 기본 설정에서는 텍스트 편지를 저장할 수 있습니다. 사진은 비공개 객체 저장소 구성이 필요하며 자동 답장에는 유료 프로젝트 설정, 모델 단가 검증과 관리자 예산 승인이 필요합니다. [배포 전 검증](docs/plans/heyagent/ci-cd.md#checks)을 참고하세요.

모든 변경은 [이슈별 worktree와 독립 리뷰](docs/architecture/agent-workflow.md#worktrees)를 거쳐 PR로 병합합니다.
[문서 목차](index.md)와 [전체 계획](docs/plans/heyagent.md)을 참고하세요.

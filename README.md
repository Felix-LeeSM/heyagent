---
type: Project
title: Hey Agent
description: 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔 프로젝트.
tags: [heyagent]
---

# Hey Agent

“오늘은 어땠어?” 일본어나 영어로 AI 펜팔에게 말을 건네면 시간이 지나 편지로 답장이 옵니다. 대화를 이어 가며 자연스러운 표현을 배웁니다.

현재 구현은 안내 화면과 상태 확인 서버, 검증 및 수동 이미지 발행 도구까지입니다. 가입과 편지 왕복은 [구현 계획](docs/plans/heyagent/milestones.md)에 있습니다.

## 개발

`mise install`로 도구를 설치한 뒤 `pnpm -C web install --frozen-lockfile`을 실행하세요.
`mise run api`와 `mise run web`을 별도 터미널에서 실행합니다. 로컬 검증은 `scripts/ci/all.sh`로 진행하며 Docker Buildx, Ruby, Python 3, jq가 필요합니다.

모든 변경은 [이슈별 worktree와 독립 리뷰](docs/architecture/agent-workflow.md#worktrees)를 거쳐 PR로 병합합니다.
[문서 목차](index.md)와 [전체 계획](docs/plans/heyagent.md)을 참고하세요.

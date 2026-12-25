---
type: Project
title: Letterway
description: 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔 프로젝트.
tags: [letterway]
---

# Letterway

일본어와 영어로 AI 펜팔에게 편지를 쓰고, 시간이 지나 도착한 답장에서 자연스러운 표현을 배웁니다.

현재 구현은 안내 화면과 상태 확인 서버, 검증 및 수동 배포 도구까지입니다. 가입과 편지 왕복은 [구현 계획](docs/plans/letterway/milestones.md)에 있습니다.

## 개발

`mise install`로 도구를 설치한 뒤 `pnpm -C web install --frozen-lockfile`을 실행하세요.
`mise run api`와 `mise run web`을 별도 터미널에서 실행합니다. 로컬 검증은 `scripts/ci/all.sh`로 진행하며 Docker Compose, Python 3, jq가 필요합니다.

모든 변경은 [이슈별 worktree와 독립 리뷰](docs/architecture/agent-workflow.md#worktrees)를 거쳐 PR로 병합합니다.
[문서 목차](index.md)와 [전체 계획](docs/plans/letterway.md)을 참고하세요.

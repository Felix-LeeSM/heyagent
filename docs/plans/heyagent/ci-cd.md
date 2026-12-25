---
type: Plan
title: heyagent CI/CD 계획
description: 공개 저장소의 ARM64 이미지 검증과 발행, 비공개 운영 저장소의 K3s 배포 경계.
tags: [heyagent, ci, cd, release]
status: stable
---

# Hey Agent 발행과 배포

## 공개 저장소 <a id="scope"></a>

PR과 main의 CI는 `scripts/ci/all.sh`와 `scripts/image.sh`로 내장 웹, Go 동작, Kustomize 기본 구성과 ARM64 이미지를 검증한다. `deploy/kustomization.yaml`은 단일 앱과 ClusterIP Service를 정의한다. 예시 이미지는 실행할 수 없다. TLS와 호스트 라우팅은 공유 Traefik이 맡는다.

## 발행 권한 <a id="permissions"></a>

- main은 관리자도 PR, Checks, Review gate를 통과해야 한다. PR에는 발행 환경을 연결하지 않는다.
- `production` 환경은 main 전용으로 유지하고 발행에만 `DOCKERHUB_TOKEN`을 제공한다. 운영 SSH, 클러스터, DB, AI 키를 이 저장소에 넣지 않는다.
- 운영자가 발행을 허용할 때만 저장소 변수 `M1_RELEASE_ENABLED=true`를 설정한다. main에서 Release를 수동 실행한다. `scripts/check-release.sh`가 기존 `vX.Y.Z` 태그와 최신 main이 실행 커밋과 일치하는지 확인한다.
- `scripts/publish.sh`가 `haradwaith/heyagent`에 게시한 결과에서 커밋과 sha256 다이제스트를 확인한다. 이미지 발행만으로 운영 상태는 바뀌지 않는다.

## 비공개 운영 저장소 <a id="rollout"></a>

검증한 이미지 다이제스트와 소스 커밋은 비공개 운영 PR에서 검토한다. 첫 설치 전 노드 여유, 전용 네임스페이스, 정책과 권한, 인증서와 DNS, 이미지 가져오기 권한을 확인한다. 운영자는 앱 전용 수동 워크플로를 사용한다. HTTPS `/healthz`에서 `X-Heyagent-Revision`과 첫 화면을 확인한다. M1에는 DB나 외부 AI 키가 필요 없다.

### 실패 대응 <a id="recovery"></a>

실패하면 추가 전환을 중지한다. 이전 앱과 현재 스키마의 호환성을 검증한 뒤 이전 다이제스트를 운영 PR로 다시 지정한다. DB는 되돌리지 않는다.

## 검증 <a id="checks"></a>

`mise install` 후 `scripts/ci/all.sh`와 `scripts/image.sh "$(git rev-parse HEAD)"`를 실행한다. Ruby, Python 3, jq와 Docker Buildx가 필요하다. 실서비스 접속 없이 검증한다.

## 리뷰 <a id="review"></a>

공개 PR에서는 이미지와 범용 리소스, 비공개 PR에서는 대상과 권한 및 릴리스 고정값을 검토한다.

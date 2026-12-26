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

검증한 이미지 다이제스트와 소스 커밋은 비공개 운영 PR에서 검토한다. 첫 설치 전 노드 여유, 전용 네임스페이스, 정책과 권한, 인증서와 DNS, 이미지 가져오기 권한을 확인한다. 운영자는 통합 수동 배포 워크플로에서 대상 heyagent를 선택한다. HTTPS `/healthz`에서 `X-Heyagent-Revision`과 첫 화면을 확인한다. M1에는 DB나 외부 AI 키가 필요 없다.

### 실패 대응 <a id="recovery"></a>

실패하면 추가 전환을 중지한다. 이전 앱과 현재 스키마의 호환성을 검증한 뒤 이전 다이제스트를 운영 PR로 다시 지정한다. DB는 되돌리지 않는다.

## 검증 <a id="checks"></a>

`mise install` 후 `scripts/ci/all.sh`와 `scripts/image.sh "$(git rev-parse HEAD)"`를 실행한다. Ruby, Python 3, jq와 Docker Buildx가 필요하다. 실서비스 접속 없이 검증한다.

## 리뷰 <a id="review"></a>

공개 PR에서는 이미지와 범용 리소스, 비공개 PR에서는 대상과 권한 및 릴리스 고정값을 검토한다.

### DB 연결 버전의 전환 전 확인

1. 승인한 커밋에서 `mise exec -- scripts/ci/all.sh` 실행 후 Playwright Chromium이 있는 격리된 환경에서 `python3 tests/browser_layout_test.py`와 `mise exec -- scripts/ci/passkey-smoke.sh`를 실행한다. 후자는 루프백 포트 5173과 8080, Docker의 임시 PostgreSQL 17을 사용한다. 가상 패스키 가입, 프로필 유지, 첫 발신, 관리자 초대, 재로그인과 앱 로그의 합성 편지·코드 누출을 검사한다. 유료 호출과 객체 저장소는 비활성화한다.
2. 비공개 운영 환경에서 공유 PostgreSQL의 앱 전용 DB·계정과 영속 볼륨, 디스크 여유를 확인한다. 합성 데이터로 신규 마이그레이션 후 직전 앱에서 로그인·기존 편지 조회가 되는지 확인한다. 최초 설치면 이전 버전이 없음을 기록한다. 현재 이미지로 다시 읽고 쓴다. 실패하면 전환을 보류한다.
3. `scripts/sync-persona-photos.sh check DIRECTORY` 2회 연속 실행으로 48개 정적 사진(일본어·영어 각 아바타 8장 `400×400` + 일상 스냅샷 16장 `<=800px`, EXIF 제거, 고유 다이제스트)의 결정론적 매니페스트 일치를 검증해 유료 모델 비교와 운영 전환의 선행 조건으로 삼는다. 승인된 `sync` 결과와 이 출력이 일치할 때만 비공개 설정(`HEYAGENT_CATALOG_JSON`)에 적용하며, 객체 키가 포함된 출력은 공개 로그나 Git에 쓰지 않는다.
4. 앱 포트는 ClusterIP로만 노출한다. 공유 Traefik과 Alloy 수집 경로, 이미지 처리 중 앱 메모리 상한·노드 여유, 재시작 수를 확인한다. 격리된 수집 경로에서 무해한 양성 대조 로그가 도착한 뒤 합성 비공개 문구가 조회되지 않아야 한다. 로컬 로그 검사로 원격 수집 확인을 대체할 수 없다.
5. 모델 비교와 단가 승인, 정적 이미지, 직전 앱 호환성, 수집·자원 검증의 증빙이 하나라도 빠지면 운영 전환을 보류한다. 운영 PR에는 결과와 커밋만 남기고 테스트 데이터나 비밀값은 남기지 않는다.

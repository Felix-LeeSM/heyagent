---
type: Plan
title: heyagent CI/CD 계획
description: M1 정적 웹과 Go 서버의 검증, ARM64 이미지 발행, 수동 배포와 복귀 조건 및 M2~M4 확장 순서.
tags: [heyagent, ci, cd, release]
status: draft
---

# heyagent CI/CD 계획

## 범위와 운영 전제 <a id="scope"></a>

M1에서 `heyagent.makana.cc`에 안내 화면과 상태 확인 경로를 제공할 수 있는 최소 배포 단위를 만든다. 현재 앱은 DB를 사용하지 않아 `app`과 `caddy`만 기동한다. [목표 구성](architecture.md#architecture)의 Postgres와 Alloy는 각 사용처가 준비될 때 추가한다. 실제 운영 배포는 별도 작업이다.

| 단계 | 변경과 검증 | 중단 조건 |
| --- | --- | --- |
| PR 및 main | `.github/workflows/ci.yml`에서 `scripts/ci/all.sh`(마지막 `scripts/ci/release.sh` 포함) 실행 후 `scripts/image.sh "$GITHUB_SHA"`로 ARM64 이미지를 발행 없이 빌드한다. 워크플로 정적 검사, Compose 설정 검증, Go 테스트와 웹 빌드, 실제 내장 파일 응답 확인 | 검사 하나라도 실패하면 머지 및 발행 보류 |
| M1 발행 | `.github/workflows/release.yml`을 main에서 직접 실행. CI 재실행과 ARM64 빌드 후 `v1.2.3` 형식의 기존 태그와 현재 main이 실행 커밋을 가리킬 때만 Docker Hub에 게시 | 잘못된 태그·다른 커밋·검증 실패·운영 잠금 상태 |
| M1 배포 | 같은 실행에서 `deploy`를 명시적으로 선택한 경우에만 별도 작업에서 태그와 main을 다시 조회하고 서울 호스트에 배포 | 고정 호스트 키 불일치, 포트 점유, 동시 배포, 이미지 풀 실패 |
| M1 DB 연결~M3 | Postgres 도입 PR에서 실제 DB 마이그레이션과 직전 바이너리 호환 검사 추가. 인증·원장·워커·사진 기능은 합성 데이터와 로컬 API 대역으로 검사 | 직전 앱과 스키마 호환성이 확인되지 않거나 실제 사용자 데이터 및 유료 호출이 CI에 필요하면 중단 |
| M4 개방 | [운영 완료 조건](ops-and-dod.md#dod)에 따라 사진 동기화·Alloy·예산 차단 검증, 모바일 브라우저 검증을 배포 조건으로 편입 | 로그 누출, 미확인 스키마 호환성 |

## 발행 권한 <a id="permissions"></a>

관리자 포함 main의 PR 및 필수 검사와 production 환경의 main 전용 배포 제한을 유지한다. 운영 키와 호스트 검증을 완료하기 전에는 발행을 활성화하지 않는다.

- PR은 `contents: read`로 실행하고 운영 환경을 참조하지 않는다. [로컬 리뷰 게이트](../../architecture/agent-workflow.md#review-gate)는 유지한다.
- 태그 자체가 임의의 워크플로 코드를 실행하지 않도록 `push` 자동 발행 대신 main의 `workflow_dispatch`에서 태그를 검증한다. [GitHub 실행 이벤트](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows)와 [환경 보호 규칙](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments)을 따른다.
- 저장소 변수 `M1_RELEASE_ENABLED=true`는 위 통제를 적용한 뒤에만 설정한다. `production`의 `DOCKERHUB_TOKEN`은 발행 단계에서만 읽는다. 대상은 `haradwaith/heyagent`이며 SSH 호스트는 공개 이미지를 익명으로 읽거나 별도 읽기 전용 자격으로 미리 로그인해야 한다.
- `production`에 `DEPLOY_SSH_KEY`와 별도 경로로 검증한 `DEPLOY_KNOWN_HOSTS`, 비밀값 `DEPLOY_HOST`(IPv4 주소)와 변수 `DEPLOY_USER`를 둔다. 해당 계정은 `/opt/heyagent` 쓰기와 Docker 사용 권한을 갖는다. Docker 접근은 호스트 관리자 수준의 신뢰가 필요하다. M1에는 AI·OCI·DB 키를 전달하지 않는다.

## 배포 전 점검

- GitHub Actions에서 `Deployment preflight`를 `main`으로 실행한다. `M1_RELEASE_ENABLED`를 설정하지 않아도 된다. `scripts/deploy.sh --check`는 고정 호스트 키, 전용 계정 인증, ARM64, 배포 디렉터리 쓰기 권한, Docker와 Compose, 미완료 배포 표시를 확인한다. 이미지 발행이나 서비스 변경은 하지 않는다.
- 개인 SSH 키를 등록하지 않는다. 전용 키의 공개키만 배포 계정에 등록하고 개인키는 `production`에 보관한다. 호스트 키는 신뢰하는 기존 관리 경로에서 대조한다. 키를 교체할 때 새 키로 점검을 통과한 뒤 기존 공개키를 제거한다.
- `deploy=true`를 선택하면 발행 전 `scripts/deploy.sh --ready`가 위 항목과 DNS A 레코드를 검사한다. 첫 배포에서는 80·443 점유 여부도 확인한다. 수동 연결 검사 성공만으로 DNS와 포트 전환이 완료되지는 않는다.

## 첫 전환과 복귀 <a id="rollout"></a>

1. `heyagent.makana.cc` A 레코드와 운영 환경의 `DEPLOY_HOST`가 승인된 배포 대상을 가리키는지 확인한다. ARM64 Linux, `docker compose up --wait --wait-timeout` 지원, `ss`, `flock`, `curl` 7.84 이상, 배포 계정 전용 `/opt/heyagent`과 디스크 여유를 점검한다.
2. `docker ps`로 80/443 점유자를 확인한다. 기존 미리보기 Caddy가 있으면 `docker inspect`로 해당 Compose 디렉터리와 구성을 확인하고 원상복구 경로를 기록한다. 운영자가 그 디렉터리에서만 `docker compose down`을 실행한다. 자동화는 타 스택을 중지하지 않는다.
3. 발행된 이미지의 `sha256` 다이제스트와 Git SHA를 함께 전달한다. 매 배포의 Compose와 Caddy 설정을 별도 디렉터리에 보관하고 프로젝트 이름과 인증서 볼륨은 유지한다. [Compose 기동](https://docs.docker.com/reference/cli/docker/compose/up/) 후 공개 HTTPS로 새 버전과 첫 화면까지 확인한다.
4. 성공한 디렉터리만 `current`로 지정한다. 전환 후 실패하면 직전 성공 구성과 이미지로 복귀하고 원래 작업은 실패로 남긴다. 첫 배포 실패라면 신규 스택만 중지한다. 이전 미리보기를 복구하려면 기록한 구성과 DNS를 별도로 확인한다. 볼륨은 삭제하지 않는다.
5. SSH 중단·호스트 재시작·복귀 실패 때는 자동 성공을 가정하지 않는다. 아래 중단 복구 절차를 따른다. 앱 복귀 시 DB와 데이터 볼륨은 그대로 유지한다. DB 도입 후 직전 앱의 호환성이 확인되지 않으면 자동 복귀를 금지한다.

### 전환 중단 복구 <a id="recovery"></a>

`/opt/heyagent/current`와 `/opt/heyagent/pending`은 각각 마지막 성공 경로와 전환 중 후보 경로를 한 줄로 담는 파일이다. 기동 전 후보를 기록하고 HTTPS 검증 성공 시 같은 파일시스템에서 `pending`을 `current`로 원자적으로 이동한다. `pending`이 남아 있으면 다음 배포가 차단된다.

- 운영자는 실행 중인 작업 종료를 확인하고 `/opt/heyagent`에서 `flock -n deploy.lock bash`로 잠금을 잡는다. 두 파일이 가리키는 경로가 `/opt/heyagent/releases/release.*` 하위의 실제 배포 디렉터리인지, Compose 프로젝트 이름과 이미지가 일치하는지 먼저 확인한다.
- `current`가 있으면 해당 디렉터리에서 `docker compose -p heyagent up -d --force-recreate --wait --wait-timeout 60`으로 복구한다. `curl -fsSi https://heyagent.makana.cc/healthz`의 `X-Heyagent-Revision`이 `revision` 파일과 같고 `/`에서 안내 화면이 나오는지 확인한다.
- 첫 전환 도중 중단되어 `current`가 없으면 확인한 `pending` 디렉터리에서만 `docker compose -p heyagent down`을 실행한 뒤 포트 해제를 확인한다. 볼륨 삭제 옵션은 사용하지 않는다.
- 복구 성공 후에만 `/opt/heyagent/pending`을 제거하고 잠금을 해제한다. 실패하면 후보, 이전 이미지와 인증서 볼륨을 보존하고 다음 배포를 보류한다.

## 실행과 검증 <a id="checks"></a>

로컬 검사는 `mise install` 후 `scripts/ci/all.sh`로 실행한다. Docker Compose 플러그인, jq와 Python 3가 필요하다. `scripts/ci/release.sh`가 워크플로 구문, 공개 포트, 내장 웹 응답과 `tests/release_test.py`의 격리된 장애 사례를 검사한다. `scripts/image.sh "$(git rev-parse HEAD)"`는 직전에 생성한 `web/build`를 사용한다. Docker Buildx와 Compose에 고정한 Caddy 이미지가 필요하다. Caddy 설정은 네트워크가 차단된 컨테이너에서 검증하며 고정된 Caddy 이미지에서 CA 번들을 추출하고 `timetzdata`를 내장한다. 실행 파일과 CA 번들만 빌드 컨텍스트에 넣는다. Docker 호스트 아키텍처에서 격리된 읽기 전용 컨테이너로 `--check-runtime`을 실행해 신뢰 루트와 현지 시간대를 확인한다. AMD64 CI는 같은 구성으로 ARM64를 교차 빌드하며 ARM64 실행 검사는 ARM64 호스트에서 수행한다. 개발 시안과 로컬 비밀 파일은 제외한다.

운영 전제 충족 후 GitHub Actions의 Release에서 main과 기존 태그를 선택한다. `deploy=false`는 발행만 한다. `deploy=true`는 같은 실행에서 검증·발행한 다이제스트만 SSH로 전달한다. 별도 실행은 다시 빌드하므로 이전 발행과 다이제스트가 다를 수 있다. 배포 중 짧은 중단이 발생한다. 성공 증거는 작업 요약의 태그·커밋·다이제스트와 배포 결과, HTTPS 응답의 커밋 일치다. 호스트 외부에서도 DNS와 HTTPS를 확인한다.

## M1 리뷰 결과 <a id="review"></a>

| 독립 검토에서 확인한 실패 조건 | 수정 및 재검증 |
| --- | --- |
| 예전 실행의 배포 작업만 재실행하면 최신 main을 덮어씀 | 발행과 배포 직전에 각각 원격 태그·main을 대조한다. 태그와 main 중 하나만 다를 때도 거부하는 테스트를 추가했다. |
| 첫 기동 도중 중단되면 직전 성공 경로가 없음 | 기동 전 후보 경로를 기록하고 미완료 전환이 있으면 후속 배포를 막는다. 첫 실패와 복귀 실패를 분리해 검증했다. |
| 성공 경로 갱신 직후 종료 신호를 받으면 기록과 실행 이미지가 달라짐 | 원자적 이동을 완료 기준으로 삼았다. 복구 함수가 완료된 후보를 다시 되돌리지 않도록 변경했다. 신호의 실제 주입은 검증하지 않았다. |

두 독립 검토자가 수정본에서 차단 사유가 해소됐음을 확인했다. 로컬 ARM64 앱과 Caddy를 격리망에서 실행해 HTTP 응답과 버전 헤더를 확인했다. 실제 발행, SSH 전환, 공개 TLS, 호스트 재시작은 운영 전 검증 대상으로 남는다.

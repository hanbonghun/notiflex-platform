# Notiflex Platform

Notiflex는 B2B 알림 SaaS 플랫폼이다. 이 저장소는 앱 코드, 쿠버네티스 매니페스트, CI 파이프라인을 담는다.

## 기술 스택

- 앱: Go 표준 라이브러리와 Valkey 클라이언트 `valkey-go`, Kafka 클라이언트 `franz-go`, OpenTelemetry SDK (외부 프레임워크 없음)
- 컨테이너: scratch 베이스 이미지, linux/amd64
- 인프라: AKS Free 티어, 노드 1대
- CI: GitHub Actions (OIDC 로그인, 저장된 키 없음)
- CD: ArgoCD (`argocd` 네임스페이스), Argo Rollouts 카나리 (`argo-rollouts` 네임스페이스)
- 외부 접근: Gateway API (AKS 애플리케이션 라우팅, istiod는 `aks-istio-system` 네임스페이스). HTTP만 열려 있고 인증은 없다
- 고객 분리: `notiflex`와 `enterprise` 네임스페이스. 앱, Valkey, 비밀번호, 관리 ID를 따로 둔다
- 캐시: Valkey 고객별 1대 (Helm으로 설치)
- 메시징: Kafka 1대 (`kafka` 네임스페이스, Strimzi는 Helm으로 설치)
- 시크릿: Key Vault, Secrets Store CSI Driver (워크로드 ID로 로그인, 저장된 키 없음)
- 모니터링: Prometheus, Grafana (`monitoring` 네임스페이스, Helm으로 설치)
- 로그: Loki, Fluent Bit (`monitoring` 네임스페이스, Helm으로 설치)
- 트레이스: Tempo (`monitoring` 네임스페이스, Helm으로 설치)
- 알림: PrometheusRule, Alertmanager (받을 곳은 아직 연결하지 않음)

## Azure 설정

| 항목 | 값 |
|------|----|
| 리소스 그룹 | `rg-notiflex` |
| 리전 | `koreacentral` |
| 클러스터 | `notiflex-cluster` |
| kubectl 컨텍스트 | `aks-notiflex` |
| ACR (`<ACR_NAME>`) | `notiflex35130` |
| 이미지 경로 | `notiflex35130.azurecr.io/notiflex/api:<TAG>` |
| Key Vault (`<KV_NAME>`) | `kv-notiflex-35130` |
| CI용 관리 ID | `id-github-ci` (ACR의 `AcrPush`, 이 저장소의 `main`만 신뢰) |
| 앱용 관리 ID | `id-notiflex-api` (비밀번호 `valkey-password`만 읽기, `notiflex`의 ServiceAccount `notiflex-api`만 신뢰) |
| enterprise 앱용 관리 ID | `id-notiflex-enterprise` (비밀번호 `enterprise-valkey-password`만 읽기, `enterprise`의 ServiceAccount `notiflex-api`만 신뢰) |

구독 ID와 테넌트 ID는 적지 않는다. 필요할 때 `az account show`로 읽는다.

## 디렉터리

- `app/`: Go 애플리케이션
- `k8s/smb/`: 쿠버네티스 매니페스트 (API, 워커, 헬스체크 CronJob, 앱의 PodMonitor와 알림 규칙 포함)
- `k8s/kafka/`: Kafka와 토픽 (ArgoCD `kafka`가 적용)
- `k8s/enterprise/`: enterprise 고객의 매니페스트 (ArgoCD `notiflex-enterprise`가 적용)
- `k8s/monitoring/`: Grafana 대시보드와 데이터소스 (ArgoCD `monitoring-config`가 적용)
- `k8s/secrets/`: Key Vault 연결 설정. 테넌트 ID가 필요해 Git에는 자리만 두고, 파일 위쪽의 명령으로 직접 적용
- `k8s/argo-rollouts/`: Argo Rollouts의 Gateway API 플러그인과 권한 (ArgoCD `argo-rollouts-config`가 적용)
- `helm-values/`: Helm 차트 설정값
- `.github/workflows/`: CI 파이프라인
- `argocd/`: `root-app.yaml`(직접 등록하는 상위 앱)과 `apps/`(root-app이 관리하는 Application). 앱을 추가하려면 `apps/`에 파일을 넣고 푸시한다
- `.claude/commands/`: 커스텀 명령 (`/update-docs`)
- `claude-context/architecture.md`: 현재 아키텍처(컴포넌트, 연결, 설정). 구성을 바꾸기 전에 읽고, 바꾼 뒤 현재 상태로 고친다
- `docs/architecture-decisions.md`: 도구와 구조를 정한 이유(ADR). 도구를 바꾸자는 의견은 이 기록을 근거로 답한다
- `docs/onboarding.md`: 새로 합류한 엔지니어용 안내. 배포 방법이나 접속 방법이 바뀌면 함께 고친다
- `command-guardrails/`: 위험한 작업의 절차(사전 확인, 실행, 사후 검증). Kafka 토픽 삭제, CronJob 수동 실행, 고객 네임스페이스 삭제
- `JOURNEY.md`: 실습 진행, 버전, 트러블슈팅 기록

## 배포 흐름

1. `app/` 변경을 `main`에 푸시하면 CI가 이미지를 빌드해 `sha-<커밋 앞 7자리>` 태그로 ACR에 올린다.
2. CI가 `k8s/smb/`의 `rollout.yaml`(API)과 `worker.yaml`(워커) 태그를 바꿔 `main`에 커밋한다.
3. ArgoCD(`notiflex-smb`)가 `main`의 `k8s/smb/`를 주기적으로 확인해 클러스터에 반영한다. prune과 selfHeal이 켜져 있다.
4. Argo Rollouts가 실제 요청의 20%를 새 버전(`notiflex-api-preview`)으로 보내고 멈춘다. 사람이 확인하고 승인하면 50%, 80%를 30초씩 거쳐 100%가 된다.

- 워커(`notiflex-worker`)는 카나리 없이 바로 바뀐다. 메시지 형식을 바꿀 때는 옛 API가 보낸 메시지도 처리할 수 있어야 한다.
- enterprise의 이미지 태그는 CI가 바꾸지 않는다. `notiflex`에서 확인한 태그를 `k8s/enterprise/rollout.yaml`에 직접 적는다.
- `k8s/smb/`와 `k8s/enterprise/`의 리소스는 `kubectl`로 직접 고치지 않고 Git으로 바꾼다. 롤백은 `git revert`로 한다. Rollout 승인과 중단만 예외로 클러스터에 직접 하고, 중단한 뒤에는 Git도 `git revert`로 맞춘다.
- 새 버전을 배포했는데 바뀌지 않으면 Rollout이 승인 대기(`Paused`)인지 먼저 본다. 이때 ArgoCD에는 `Suspended`로 표시된다.
- 외부에 공개할 경로는 `k8s/smb/gateway.yaml`의 HTTPRoute에 하나씩 추가한다. `/metrics`는 공개하지 않는다.
- CI가 `main`에 커밋하므로 작업 전에 `git pull`을 먼저 한다.
- PodMonitor, ServiceMonitor, PrometheusRule에는 `release: kube-prometheus` 라벨을 붙인다. 없으면 Prometheus가 읽지 않는다.

## 행동 규칙

- 변경하기 전에 현재 상태를 먼저 확인한다.
- 리소스를 만들거나 바꾸거나 지우는 명령은 내용을 설명하고 확인받은 뒤 실행한다.
- `command-guardrails/`에 절차가 있는 작업은 먼저 그 파일을 읽고 순서대로 진행한다. 사전 확인에서 걸리면 멈추고 알린다. 절차가 없는 삭제 작업은 같은 형식으로 순서를 먼저 보여주고 확인받는다.
- 모든 kubectl 명령에 `--context aks-notiflex`를 지정한다.
- 키, 토큰, 비밀번호를 커밋하지 않는다. 이 저장소는 공개 상태다.

# Notiflex 여정 기록

이 파일은 독자가 실제로 진행한 내용을 기록한다. AI가 각 챕터 완료 시 자동으로 업데이트한다.

## 진행 현황

| 챕터 | 서브챕터 | 상태 | 완료일 | 비고 |
|------|---------|------|--------|------|
| ch2 | 2.2 설치 확인 | ✅ | 2026-12-23 | 2.7 커밋 전에 확인 |
| ch2 | 2.3 Azure CLI 설정 | ✅ | 2026-12-22 | 공급자 7개 등록 확인, koreacentral vCPU 한도 4 (전체, DASv5 모두) |
| ch2 | 2.4 GitHub 저장소 | ✅ | 2026-12-23 | 2.7 커밋 전에 확인. 비공개로 시작했고 3.4에서 공개로 전환 |
| ch2 | 2.5 AKS 클러스터 | ✅ | 2026-12-22 | Free 티어, OIDC issuer 켬. 시스템 Pod requests: CPU 992m / 3860m, 메모리 1Gi (생성 직후) |
| ch2 | 2.6 빌드/배포 | ✅ | 2026-12-22 | ACR Basic 생성, Pod 2개 Running. 배포 후 노드 CPU requests 1087m / 3860m |
| ch2 | 2.7 첫 커밋 | ✅ | 2026-12-23 | |
| ch3 | 3.2 GitOps 도구 | ✅ | 2026-12-23 | notiflex-smb Synced/Healthy. ArgoCD 매니페스트에 requests가 없어 노드 예약량은 설치 전과 같음 (CPU 1087m). 실제 사용량은 Pod 7개 합계 CPU 약 9m, 메모리 약 216Mi (3장 종료 시, 유휴 상태) |
| ch3 | 3.3 기능 추가 | ✅ | 2026-12-23 | v0.1.1 `/version` 배포. git revert로 v0.1.0 롤백 후 다시 v0.1.1로 복구 확인 |
| ch3 | 3.4 CI | ✅ | 2026-12-23 | GitHub Actions, OIDC 로그인(키 없음), AcrPush만 부여. 비공개 저장소의 무료 사용량이 소진되어 저장소를 공개로 전환 |
| ch3 | 3.5 CI-CD 연결 | ✅ | 2026-12-23 | app/ 푸시만으로 배포 확인. CI 약 45초, ArgoCD 감지까지 약 4분 |
| ch4 | 4.2 메트릭 모니터링 | ✅ | 2026-12-24 | kube-prometheus-stack을 Helm으로 설치. 노드 CPU requests 1087m → 1307m (33%). Prometheus에 8Gi 디스크를 붙이고 10일 보관. 앱에 `/metrics`를 추가하고 ServiceMonitor로 등록해 HTTP 요청 수도 수집 |
| ch4 | 4.3 로그 수집 | ✅ | 2026-12-24 | Loki와 Fluent Bit을 Helm으로 설치. 노드 CPU requests 1307m → 1327m (34%). Loki에 8Gi 디스크를 붙이고 7일 보관. Grafana에 데이터소스를 등록하고 `{namespace="notiflex"}` 조회 확인. 앱이 시작할 때만 로그를 남겨 요청 로그를 추가 |
| ch4 | 4.4 알림 | ✅ | 2026-12-24 | `PodRestartTooMany` 규칙을 `k8s/smb/`에 두고 ArgoCD로 반영, Prometheus 로드 확인. promtool로 재시작 0~3회를 시험. 클러스터에서 실제로 울려 보지는 않았고, 알림을 받을 곳(Slack 등)은 연결하지 않음 |
| ch5 | 5.2 트래픽 관리 | ✅ | 2026-12-25 | AKS 애플리케이션 라우팅의 Gateway API 사용. 공인 IP로 `/health`, `/version`, `/id` 응답 확인, `/metrics`는 공개하지 않음(404). HTTP만 열었고 인증 없음. 노드 CPU requests 1327m → 2527m (65%), 메모리 1826Mi → 6178Mi (52%). istiod가 500m, 2Gi씩 2개, Envoy가 100m, 128Mi씩 2개 |
| ch5 | 5.3 무중단 배포 | ✅ | 2026-12-25 | Argo Rollouts로 Blue/Green 전환. 자동 승격 대신 사람이 승인하고, 옛 버전은 전환 후 5분 유지. 앱에 SIGTERM 종료 처리와 preStop 5초 추가. 단계마다 외부에서 초당 약 10회 호출해 실패 0건 확인 (총 2263건). 되돌리기는 시험하지 않음. 두 버전이 함께 떠 있을 때 노드 CPU requests 2627m (68%) |
| ch6 | 6.1 캐시 | ✅ | 2026-12-25 | Valkey를 Helm으로 1대 설치하고 1Gi 디스크에 1초마다 기록. `/id` 번호를 `INCR`로 생성해 Pod 2개에 동시 100회 호출해도 중복 없음. 전환 중 외부 호출 338건 실패 0건. Valkey를 재시작하면 `/id`만 약 11초 503이고 번호는 이어짐. 강제 종료는 시험하지 않음. 비밀번호는 쿠버네티스 Secret에 두었고 6.2에서 Key Vault로 옮길 예정. 두 버전이 함께 떠 있을 때 노드 CPU requests 2677m (69%) |
| ch6 | 6.2 시크릿 관리 | ✅ | 2026-12-25 | Valkey 비밀번호를 Key Vault로 옮기고 앱은 워크로드 ID로 읽음(저장된 키 없음). 앱 ID의 권한은 이 Key Vault의 `Key Vault Secrets User` 하나. 전환 중 외부 호출 339건 실패 0건, `/id` 번호 이어짐. 비밀번호를 바꿔도 앱 재시작 없이 다시 연결되는 것은 로컬에서만 확인. Valkey 서버는 쿠버네티스 Secret을 계속 읽으므로 교체할 때 두 곳을 함께 바꿔야 함. 애드온의 CPU requests 49m |
| ch6 | 6.3 Canary 전환 | ✅ | 2026-12-25 | 20%에서 사람이 승인하고 50%, 80%를 30초씩 거쳐 100%. Gateway API 플러그인이 HTTPRoute의 비율을 조절. 임시 네임스페이스에서 전환과 중단을 먼저 시험한 뒤 Rollout을 지우지 않고 전략만 변경. 20% 단계에서 외부 호출 435건 중 83건(19%)이 새 버전으로 감. 전략 변경 436건, 100%까지 진행 821건 모두 실패 0건. 실제 서비스에서 중단은 시험하지 않음. 카나리 중 새 버전의 메트릭이 빠지던 문제는 PodMonitor로 바꿔 해결(다음 카나리에서 확인 필요) |
| ch6 | 6.4 아키텍처 정리 | ✅ | 2026-12-25 | `claude-context/architecture.md`에 컴포넌트, 연결, 설정을 클러스터에서 조회해 정리 |
| ch7 | 7.2 멀티 노드풀 | ⬜ | | vCPU 한도 4개를 모두 써서 `apipool`, `workerpool`, `opspool`을 노드 0대로만 생성(2026-12-25). 워크로드는 아직 분리되지 않았고 모두 `systempool`에서 실행. 임시 Pod로 nodeSelector가 맞지 않을 때의 Pending 확인. 앱의 nodeSelector는 아직 추가하지 않음 |
| ch7 | 7.3 App of Apps | ✅ | 2026-12-25 | root-app이 `argocd/apps/`의 앱 3개(`notiflex-smb`, `monitoring-config`, `argo-rollouts-config`)를 관리. 등록할 때 파드가 다시 뜨지 않았고 외부 호출 384건 실패 0건. `monitoring-config`를 지우자 약 1초 만에 다시 만들어지고 대시보드는 유지됨. Helm으로 설치한 도구는 아직 옮기지 않음 |
| ch7 | 7.4 멀티테넌시 | ✅ | 2026-12-25 | `enterprise` 네임스페이스에 앱 2개, Valkey, ResourceQuota를 만들고 비밀번호와 관리 ID를 분리. 번호가 고객별로 따로 증가하고, 상대 Valkey는 `WRONGPASS`, 상대 Key Vault 비밀번호는 `Forbidden`으로 거부됨. 외부에는 공개하지 않음 |
| ch8 | 8.1 메시징 | ✅ | 2026-12-25 | Kafka 1대와 `notifications` 토픽까지 설치(2026-12-25). 6개 중 3개만 읽고 Kafka를 재시작한 뒤 나머지 3개를 이어 읽음. 접수 API와 워커를 배포하고, 워커를 멈춘 동안 넣은 5건이 재개 후 모두 처리됨. 카나리를 거쳐 100%로 전환하는 동안 외부 호출 909건 실패 0 |
| ch8 | 8.2 트레이싱 | ✅ | 2026-12-25 | Tempo와 Grafana 데이터소스까지 설치(2026-12-25). 시험 트레이스를 보내고 Tempo를 재시작한 뒤에도 조회됨. API와 워커에 트레이싱을 넣어 `/notifications`의 Valkey, Kafka, 워커 구간이 한 트레이스로 이어짐. 카나리를 거쳐 100%로 전환하는 동안 외부 호출 747건 실패 0 |
| ch8 | 8.3 CronJob | ✅ | 2026-12-25 | 5분마다 `/health`를 호출. 정상 주소는 `Complete`, 없는 주소는 재시도 1번 뒤 `Failed`가 되고 Prometheus에도 잡힘. `command-guardrails/`에 위험 작업 절차 3개 작성 |
| ch9 | 9.1 저장소 분석 | ✅ | 2026-12-25 | 파일 60개 3,144줄, 커밋 71개(CI가 만든 것 10개). 매니페스트가 905줄로 앱 코드 610줄보다 많음. ArgoCD 앱 6개 모두 `Synced`, `Healthy`이고, ArgoCD가 관리하지 않는 Helm 설정 7개도 Git과 일치 |
| ch9 | 9.2 회고 | ✅ | 2026-12-25 | `CLAUDE.md`가 36줄에서 78줄로 늘고, 이유는 ADR, 현재 구성은 `claude-context/`, 절차는 `command-guardrails/`로 나뉨. 반복된 선택 기준은 관리형 우선, Git으로 관리, Grafana로 통합, 1대에 맞춘 축소 |
| ch9 | 9.3 온보딩 문서 | ✅ | 2026-12-25 | `docs/onboarding.md` 작성. 조회 명령과 테스트는 실행해 확인했고, 접속 설정과 배포 승인·중단 명령은 이번에 다시 실행하지 않음 |
| ch9 | 9.4 GitAIOps 분석 | ✅ | 2026-12-25 | Git은 기준과 기록, AI는 제안과 작성, Ops는 반영과 관측을 맡고, 겪은 문제가 다시 규칙과 절차로 쌓이는 구조로 정리 |
| ch9 | 9.5 마무리 | ✅ | 2026-12-25 | 다음 단계의 우선순위를 HTTPS와 인증, 알림 받을 곳, 네트워크 정책, 중복 처리, 노드 추가 순으로 정리. 환경 초기화는 하지 않음 |

## 도구 선택 기록

독자가 3-프롬프트 패턴(탐색→비교→실행)에서 실제로 선택한 도구와 이유를 기록한다.

| 영역 | 선택 | 검토한 대안 | 선택 이유 |
|------|------|-----------|----------|
| 배포 자동화 (ch3.2) | ArgoCD | Flux, GitHub Actions 직접 배포, Spinnaker, Jenkins X | 웹 화면으로 배포 상태 확인, selfHeal, 자료가 많고 책의 이후 장과 이어짐 |
| CI (ch3.4) | GitHub Actions | 따로 비교하지 않음 (책 구성을 따름) | 저장소가 GitHub에 있어 별도 서버가 필요 없고, Azure에 키 없이 OIDC로 로그인할 수 있음 |
| 메트릭 모니터링 (ch4.2) | Prometheus + Grafana | 따로 비교하지 않음 (책 구성을 따름) | 구독료가 없고, 쿠버네티스 모니터링에 널리 쓰이며, 이후 로그와 트레이스도 Grafana에서 함께 볼 수 있음 |
| 로그 수집 (ch4.3) | Loki + Fluent Bit | 따로 비교하지 않음 (책 구성을 따름) | 라벨만 색인해 자원을 적게 쓰고, 이미 설치한 Grafana에서 메트릭과 함께 볼 수 있음 |
| 알림 (ch4.4) | PrometheusRule + Alertmanager | Loki ruler, Grafana Alerting (책의 추천을 따름) | 4.2에서 함께 설치되어 추가 설치가 없고, 규칙을 Git에 두어 ArgoCD로 반영할 수 있음 |
| 트래픽 관리 (ch5.2) | Gateway API (AKS 애플리케이션 라우팅) | Ingress, Istio 애드온, Application Gateway for Containers | Ingress는 기능 추가가 멈췄고 쿠버네티스가 Gateway API를 권장함. AKS가 설치와 관리를 맡고, 입구 기능만 필요해 서비스 메시는 쓰지 않음 |
| 무중단 배포 (ch5.3) | Argo Rollouts Blue/Green | 롤링 업데이트, 카나리 (도구는 따로 비교하지 않고 책 구성을 따름) | 새 버전을 미리보기 Service로 확인한 뒤 한 번에 전환하고 바로 되돌릴 수 있음. ArgoCD, CI 흐름을 그대로 쓸 수 있음 |
| 클러스터 (ch2.5) | AKS Free 티어, 노드 1대 | GKE(책 구성), AKS Automatic, Spot 노드 | vCPU 한도가 4개이고 AKS 시스템 노드풀은 Spot을 쓸 수 없어 4 vCPU 노드 1대로 구성 |
| 앱 이미지 (ch2.6) | Go 단일 실행 파일 + scratch | alpine 등 OS 기반 이미지 (책 구성을 따름) | 실행 파일 하나만 있으면 되어 이미지가 작고 관리할 대상이 적음 |
| 저장소 공개 여부 (ch3.4) | 공개 | 비공개 유지 | 비공개 저장소의 Actions 무료 사용량이 소진됨. 저장된 키가 없고 나중에 비공개로 되돌릴 수 있음 |
| 캐시 (ch6.1) | Valkey (공식 Helm 차트) | Redis, Bitnami 차트 | 라이선스가 BSD이고 Redis 명령을 그대로 쓸 수 있음. Bitnami 차트는 이미지 태그가 `latest`라 버전을 고정한 공식 차트를 사용 |
| 시크릿 관리 (ch6.2) | Key Vault + Secrets Store CSI Driver | External Secrets Operator, Sealed Secrets, 쿠버네티스 Secret (책의 추천을 따름) | AKS 애드온이라 설치와 관리를 Azure가 맡고, 저장된 키 없이 워크로드 ID로 읽을 수 있음. 앱은 값을 쿠버네티스 Secret에 복사하지 않고 파일로 받음 |
| 배포 전략 (ch6.3) | Argo Rollouts Canary + Gateway API 플러그인 | Blue/Green 유지, 플러그인 없는 Canary(책 구성) | 새 버전의 문제를 일부 요청에서 먼저 발견할 수 있음. 플러그인이 없으면 Gateway가 옛 버전으로만 요청을 보내 비율이 실제 트래픽에 반영되지 않음 |
| 노드 분리 (ch7.2) | 분리하지 않음 (역할별 노드풀은 0대로만 생성) | 역할별 노드풀에 노드 배치(책 구성) | vCPU 한도 4개를 이미 모두 써서 노드를 늘릴 수 없음. 실제 CPU 사용량이 낮아 노드 1대로도 동작함 |
| 여러 앱 관리 (ch7.3) | App of Apps | ApplicationSet, 수동 등록 | 모양이 서로 다른 앱이 몇 개뿐이라 템플릿이 필요 없고, 폴더에 파일만 추가하면 앱이 등록됨 |
| 멀티테넌시 (ch7.4) | 네임스페이스 분리, 고객별 Valkey와 관리 ID | 공유 Valkey(책의 방식), vCluster, 클러스터 분리 | 공유하면 비밀번호가 같아 서로의 데이터를 읽을 수 있고 번호도 섞임. 클러스터를 나누기에는 vCPU 한도와 비용이 부족함 |
| 메시징 (ch8.1) | Kafka (Strimzi, KRaft 1대) | RabbitMQ, NATS, Valkey Streams | 실무에서 많이 쓰여 배울 가치가 크고, Kafka와 토픽을 YAML로 적어 ArgoCD로 관리할 수 있음. 메시지가 디스크에 남아 워커가 멈춰도 이어서 처리함 |
| 트레이싱 (ch8.2) | Tempo (단일 실행) | 따로 비교하지 않음 (책 구성을 따름) | 이미 쓰는 Grafana에서 메트릭, 로그와 함께 볼 수 있음. 앱이 하나뿐이라 OTel Collector 없이 앱이 OTLP로 바로 보냄 |
| 배치 자동화 (ch8.3) | 쿠버네티스 CronJob | 외부 cron, Argo Workflows (책의 추천을 따름) | 쿠버네티스 기본 기능이라 추가 설치가 없고, 매니페스트를 ArgoCD가 관리함. 실패는 이미 있는 `KubeJobFailed` 알림이 잡음 |

## 현재 버전

| 컴포넌트 | 버전 | 변경 이력 |
|---------|------|----------|
| Kubernetes (AKS) | 1.36.6 | 2026-12-22 생성 |
| Go | 1.26 | 2026-12-25 valkey-go가 요구해 1.25에서 올림 |
| Notiflex 이미지 | sha-1cf78de (enterprise는 sha-5bb0970) | 2026-12-22 v0.1.0 최초 배포, 2026-12-23 v0.1.1 `/version` 추가, 이후 CI가 sha 태그로 배포, 2026-12-24 `/metrics`와 요청 로그 추가, 2026-12-25 종료 처리 추가, 같은 코드를 로컬에서 v0.2.0으로 빌드해 Blue/Green 과정 확인, `/id`를 Valkey로 변경, 비밀번호를 Key Vault에서 읽도록 변경, 같은 코드로 카나리 배포 확인, `/notifications`와 워커 추가, 트레이싱 추가 |
| franz-go | v1.22.5 | 2026-12-25 Kafka 클라이언트로 추가 |
| ArgoCD | v3.6.7 | 2026-12-23 설치 |
| kube-prometheus-stack (Helm) | 96.9.4 | 2026-12-24 설치 |
| Prometheus | v3.17.0 | 2026-12-24 설치 |
| Grafana | 13.4.1 | 2026-12-24 설치 |
| Alertmanager | v0.35.1 | 2026-12-24 설치 |
| Loki | 3.7.11 (차트 grafana-community/loki 22.6.1) | 2026-12-24 설치 |
| Fluent Bit | 5.2.2 (차트 fluent/fluent-bit 0.59.1) | 2026-12-24 설치 |
| Tempo | 3.1.2 (차트 grafana-community/tempo 3.2.2) | 2026-12-25 설치 |
| Gateway API CRD | v1.5.1 | 2026-12-25 AKS가 설치 |
| Istio (istiod, Envoy) | 1.31.4 | 2026-12-25 AKS가 설치 |
| Argo Rollouts | v1.11.0 | 2026-12-25 설치 |
| Rollouts Gateway API 플러그인 | v0.18.0 | 2026-12-25 설치, 해시 고정 |
| Strimzi | 1.4.0 | 2026-12-25 설치 |
| Kafka | 4.4.0 | 2026-12-25 설치 |
| Valkey | 9.2.2 (차트 valkey-io/valkey 1.1.1) | 2026-12-25 설치 |
| Secrets Store CSI Driver | v1.5.7 (Azure provider v1.8.2) | 2026-12-25 AKS 애드온으로 설치 |
| OTel SDK (Go) | v1.48.0 | 2026-12-25 추가 |

## 현재 리소스

| 노드풀 | 머신 타입 | 노드 수 | 주요 워크로드 |
|--------|----------|---------|-------------|
| systempool | Standard_D4as_v5 | 1 | AKS 시스템 Pod, notiflex-api x4(고객별 2개), Valkey x2(고객별 1개), Secrets Store CSI Driver, ArgoCD, Prometheus, Grafana, Loki, Fluent Bit, istiod x2, Gateway(Envoy) x2, Argo Rollouts, Strimzi, Kafka x1, notiflex-worker x1, Tempo |
| apipool, workerpool, opspool | Standard_D2as_v5 | 각 0 | 없음 (vCPU 한도 때문에 노드를 늘릴 수 없음) |

## 트러블슈팅 이력

독자가 겪은 문제와 해결 방법을 기록한다. 같은 문제를 다시 겪지 않도록 한다.

| 챕터 | 문제 | 해결 |
|------|------|------|
| ch3 | 비공개 저장소에서 GitHub Actions 무료 사용량(월 $12)이 소진되고 예산이 $0이라 실행할 수 없음 | 커밋 기록에 민감정보가 없는지 확인한 뒤 저장소를 공개로 전환. 공개 저장소는 기본 러너가 무료 |
| ch3 | `argocd app get`에서 `PermissionDenied` | 앱 이름 오타. ArgoCD는 없는 앱에도 같은 오류를 내므로 `argocd app list`로 이름부터 확인 |
| ch3 | 워크플로 파일을 푸시한 직후 `gh workflow run`이 404 | GitHub가 워크플로를 등록하기 전이었음. 몇 초 뒤 다시 실행하면 성공 |
| ch4 | 책의 `grafana/loki` 차트는 2026-03부터 기업용(GEL) 전용이고 `grafana/fluent-bit` 차트는 지원 중단 상태 | `grafana-community/loki`와 공식 `fluent/fluent-bit` 차트로 설치 |
| ch4 | Loki 차트에서 `Monolithic` 모드만 지정하면 `more than zero replicas configured for both` 오류로 렌더링 실패 | 다른 모드의 `read`, `write`, `backend` replicas를 0으로 지정 |
| ch4 | 새로 배포한 파드의 로그가 약 45초 동안 Loki에 없음 | Fluent Bit이 새 로그 파일을 주기적으로 찾기 때문. 파일을 찾은 뒤에는 처음부터 읽어 빠진 로그가 없음 |
| ch4 | 책의 재시작 알림 `increase(...[5m]) > 2`가 재시작 2회에도 울림 | `increase`는 추정값이라 2회가 2.22로 계산될 수 있음. 기준을 2.5로 바꿔 3회부터 울리게 함 |
| ch5 | 책의 HTTPRoute는 `/` 전체를 열어 `/metrics`까지 공개됨 | 필요한 경로만 `Exact`로 지정 |
| ch5 | Gateway Service의 `appProtocol`이 `http`라 Azure 상태 프로브가 `/`를 확인해 실패할 수 있다고 가이드가 경고 | 실제 프로브는 노드의 `/healthz`(10256 포트)를 확인하고 있어 조치하지 않음 |
| ch5 | 앱에 종료 처리가 없어 Pod가 내려갈 때 처리 중인 요청이 끊길 수 있음 | SIGTERM을 받으면 처리 중인 요청을 마치고 종료하도록 수정하고 preStop으로 5초 대기 |
| ch5 | `deployment.yaml` 삭제와 `rollout.yaml` 추가를 한 커밋에 넣으면 새 Pod가 준비되기 전에 옛 Pod가 삭제될 우려 | Rollout을 먼저 배포해 요청이 옮겨진 것을 확인한 뒤 Deployment를 삭제 |
| ch5 | 미리보기 Service에 `app: notiflex-api` 라벨을 붙이면 ServiceMonitor가 같은 Pod를 두 번 수집 | 라벨을 `app: notiflex-api-preview`로 지정 |
| ch6 | 책의 재시도 방식(10회 실패 시 종료)이면 Valkey 장애 때 앱 전체가 재시작을 반복할 수 있음 | 백그라운드에서 계속 재시도하고, 연결되지 않은 동안 `/id`만 503을 반환 |
| ch6 | Key Vault 역할을 부여한 직후 `az keyvault secret set`이 `Forbidden` | 역할이 전파되기 전이었음. 약 1분 뒤 다시 실행해 성공 |
| ch6 | SecretProviderClass에 테넌트 ID가 필요한데 저장소가 공개 상태 | Git에는 자리만 비워 두고(`k8s/secrets/`) 값을 채워 직접 적용. 클러스터를 새로 만들면 다시 적용해야 함 |
| ch6 | CI가 끝나 태그가 커밋됐는데 `gh run list`에 실행이 나타나지 않음 | GitHub 목록이 늦게 갱신된 것으로 추정. 봇의 `deploy:` 커밋으로 완료를 확인 |
| ch6 | 책의 Canary 설정에는 `trafficRouting`이 없어 외부 요청이 새 버전으로 가지 않음 | Argo Rollouts가 `notiflex-api`를 옛 버전에만 연결하기 때문(소스 확인). Gateway API 플러그인을 추가해 HTTPRoute의 비율을 조절 |
| ch6 | 책은 Rollout을 삭제하고 다시 만들어 그 사이 Pod가 모두 사라짐 | 삭제하지 않고 전략만 변경. 새 Pod 없이 바뀌고 호출 실패 0건 |
| ch6 | ArgoCD의 selfHeal이 배포 중 바뀐 비율을 Git 값으로 되돌릴 수 있음 | `ignoreDifferences`로 비율만 비교에서 제외. `RespectIgnoreDifferences`는 추가한 경로까지 무시될 수 있어 쓰지 않음 |
| ch6 | 카나리 20% 단계의 새 Pod가 약 3분 동안 Prometheus에 수집되지 않음 | ServiceMonitor가 옛 버전만 가리키는 Service를 따라가기 때문. Pod를 직접 수집하는 PodMonitor로 바꾸고 버전 구분 라벨을 붙임 |
| ch7 | `apipool`을 1대로 늘리면 `ErrCode_InsufficientVCPUQuota` | koreacentral의 남은 vCPU가 0인데 2개가 필요함. 무료 계정은 한도 증가를 요청할 수 없어 0대로 둠. 노드를 하나 더 띄우는 방식의 업그레이드도 같은 이유로 실패할 수 있음 |
| ch7 | 책은 sync-wave의 앞 앱이 Healthy가 되어야 다음 앱이 시작된다고 설명 | ArgoCD는 기본으로 Application의 상태를 확인하지 않는 것으로 알고 있어(직접 시험하지 않음) sync-wave에 의존하지 않음 |
| ch7 | ResourceQuota만 걸면 자원 요청값이 없는 Valkey 초기화 컨테이너 때문에 Pod가 거부될 수 있음 | LimitRange로 기본 요청값을 채움 |
| ch7 | `id-notiflex-api`가 Key Vault 전체를 읽을 수 있어 다른 고객의 비밀번호도 읽을 수 있음 | 권한 범위를 비밀번호 하나로 줄임 |
| ch8 | 책의 Kafka 4.1을 최신 Strimzi 1.4.0이 지원하지 않음 | 지원하는 4.4.0 사용 |
| ch8 | 책의 예약(CPU 700m)을 쓰면 노드 예약이 약 90%가 됨 | Strimzi 100m, Kafka 250m, Topic Operator 50m으로 줄여 설치 후 82% |
| ch8 | 책은 `/id`를 호출할 때마다 Kafka로 보내고 API가 직접 읽음 | Kafka가 멈춰도 `/id`가 동작하도록 접수 경로 `/notifications`와 워커를 따로 만듦. 라이브러리는 책의 sarama 대신 외부 의존성이 적은 franz-go 사용 |
| ch8 | Kafka가 멈춘 동안 503으로 답한 알림이 Kafka가 살아난 뒤 처리됨(로컬 시험) | 저장 여부를 모른 채 시간이 초과되기 때문. 고객이 다시 보내면 두 번 처리될 수 있음. 실제로 발송하기 전에 요청 고유 번호로 중복을 걸러야 함 |
| ch8 | 책의 `grafana/tempo` 차트는 지원이 중단되고 Tempo 2.9에 머묾 | `grafana-community/tempo` 차트로 3.1.2 설치 |
| ch8 | Tempo 차트에서 쓰지 않는 Jaeger 수신을 끄려고 `receivers.jaeger: null`을 넣으면 `nil pointer` 오류로 렌더링 실패 | 차트가 Jaeger 값을 항상 읽기 때문. `config` 본문을 직접 적어 OTLP만 받게 함 |
| ch8 | 책은 `OTEL_EXPORTER_OTLP_ENDPOINT`를 `주소:4317`로만 적음 | SDK가 URL 형식을 요구하는 것으로 알고 있어 `http://`를 붙임(없는 형식은 시험하지 않음). `http://`는 암호화하지 않는다는 뜻 |
| ch8 | 방금 보낸 트레이스가 Tempo 검색에 나오지 않음 | 검색에는 최대 약 30초 늦게 나타남. 번호로 열면 바로 보임 |
| ch8 | `KubeJobFailed` 알림은 실패한 Job이 남아 있는 동안 계속 울림 | 서비스가 복구돼도 꺼지지 않을 수 있어 `ttlSecondsAfterFinished`로 1시간 뒤 Job을 지움 |
| ch8 | 책의 CronJob은 `curl` 이미지에 `latest` 사용 | 내용이 바뀌지 않도록 `8.24.0`으로 고정 |
| ch8 | 책의 고객 삭제 절차는 Application을 먼저 지우면 ArgoCD가 안의 리소스도 정리한다고 설명 | 우리 Application에는 finalizer가 없어 리소스가 그대로 남음. 매니페스트를 먼저 지워 정리한 뒤 Application을 지우도록 절차를 바꿈(실제로 삭제해 보지는 않음) |

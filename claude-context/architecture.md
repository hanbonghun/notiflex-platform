# 현재 아키텍처

2026-12-25, 8장 완료 시점에 클러스터를 조회해 정리했다. 구성이 바뀌면 이 파일을 현재 상태로 고친다.

이 저장소의 지식은 세 곳에 나눠 둔다.

- `CLAUDE.md`: 작업 규칙과 설정값. AI가 대화마다 자동으로 읽는다.
- `claude-context/`: **지금** 어떤 구성이고 어떻게 연결되는지. 이 파일이다.
- `docs/architecture-decisions.md`: **왜** 그렇게 정했는지. 결정이 쌓이는 기록이다.

진행 과정, 버전, 트러블슈팅은 `JOURNEY.md`에 있다. 저장소가 공개라 테넌트 ID, 구독 ID, 공인 IP, 비밀번호는 적지 않는다.

## 클러스터

| 항목 | 값 |
|------|----|
| 클러스터 | `notiflex-cluster` (AKS Free 티어, Kubernetes 1.36.6) |
| 리전 | `koreacentral` |
| 노드풀 | `systempool`, `Standard_D4as_v5` 1대 (4 vCPU, 16GiB). 시스템 Pod와 앱이 함께 쓴다. `apipool`, `workerpool`, `opspool`은 노드 0대라 여기에 Pod를 배치하면 Pending이 된다 |
| 켜 둔 AKS 기능 | OIDC issuer, 애플리케이션 라우팅의 Gateway API, Key Vault 시크릿 애드온 |
| 이미지 저장소 | ACR `notiflex35130` |
| 비밀 저장소 | Key Vault `kv-notiflex-35130` |

노드가 1대라 노드가 멈추면 전체가 멈춘다. vCPU 한도가 4라 노드를 늘릴 수 없다.

## 요청이 지나는 길

```text
인터넷 (HTTP 80, 인증 없음)
  │
  ▼
Azure 로드밸런서
  │
  ▼
Envoy x2 ............ Gateway notiflex-gateway (설정은 istiod가 전달)
  │                   HTTPRoute notiflex-route: /health, /version, /id만 통과
  │                   평소 notiflex-api 100, 배포 중에는 notiflex-api-preview와 나눔
  ▼
notiflex-api Pod x2 .. Service notiflex-api가 고른 현재 버전 (Rollout이 관리)
  │        │
  │        └─ /mnt/secrets/valkey-password (파일)
  │              ▲
  │              └─ Secrets Store CSI Driver ← Key Vault
  ▼
Service valkey:6379 → Valkey x1 → 디스크 1Gi
```

- 앱: Go, 포트 8080. `/id`는 Valkey의 `notiflex:id`를 `INCR`로 1 올려 만든다. Valkey에 연결할 수 없으면 `/id`만 503이고 나머지 경로는 응답한다.
- 알림: `POST /notifications`(외부 비공개)가 Kafka의 `notifications` 토픽에 넣고 202로 답한다. `notiflex-worker`가 꺼내 처리하며, 지금은 발송 대신 로그만 남긴다. Kafka가 멈추면 이 경로만 503이다. `KAFKA_BROKER`가 없는 enterprise에는 이 경로가 없다.
- 워커는 처리한 뒤 읽은 위치를 저장한다. 같은 알림을 두 번 처리할 수는 있고, 중복은 아직 거르지 않는다.
- 트레이스: 요청마다 Valkey와 Kafka 구간을 기록하고, Kafka 메시지 헤더에 번호를 실어 워커까지 잇는다. 로그의 `trace_id`로 서로 찾아갈 수 있다. `/health`와 `/metrics`는 기록하지 않는다. Tempo가 멈춰도 요청 처리는 그대로다. `OTEL_EXPORTER_OTLP_ENDPOINT`가 없는 enterprise는 기록하지 않는다.
- `/metrics`는 외부에 공개하지 않고 클러스터 안에서 Prometheus만 읽는다.
- Pod가 내려갈 때 5초 기다린 뒤 SIGTERM을 받고, 처리 중인 요청을 최대 20초까지 마친다. 그 뒤 남은 트레이스를 최대 3초 동안 보낸다.

## 고객 분리

| | `notiflex` | `enterprise` |
|---|---|---|
| 외부 공개 | Gateway | 안 함. `port-forward`로 확인 |
| 이미지 태그 | CI가 변경 | 사람이 직접 변경 |
| 카나리 | 요청 비율 20 → 50 → 80% | Pod 2개 중 1개를 바꾸고 승인 대기 |
| 데이터 | 자기 Valkey | 자기 Valkey |
| Key Vault 비밀번호 | `valkey-password` | `enterprise-valkey-password` |
| 관리 ID | `id-notiflex-api` | `id-notiflex-enterprise` |
| 자원 상한 | 없음 | ResourceQuota: CPU 예약 500m, 메모리 예약 512Mi, Pod 10개 |

관리 ID는 각각 자기 비밀번호만 읽을 수 있다. 네트워크 정책 기능이 꺼져 있어 서로 접속을 시도할 수는 있고, 비밀번호로 막는다. 노드는 함께 쓴다.

## 비밀번호가 전달되는 길

| 쓰는 곳 | 읽는 곳 | 방식 |
|---------|---------|------|
| notiflex-api | Key Vault의 `valkey-password` | 파일. ServiceAccount `notiflex-api`가 관리 ID `id-notiflex-api`로 로그인한다. 저장된 키가 없다 |
| enterprise의 notiflex-api | Key Vault의 `enterprise-valkey-password` | 같은 방식. 관리 ID는 `id-notiflex-enterprise` |
| Valkey 서버 | 쿠버네티스 Secret `valkey` | Helm 차트가 Secret을 읽는다 |

비밀번호를 교체할 때는 두 곳을 함께 바꾼다. 앱의 연결 설정(`SecretProviderClass`)은 테넌트 ID가 필요해 Git에는 자리만 두고 `k8s/secrets/`의 파일을 직접 적용한다.

## 배포가 진행되는 길

```text
app/ 푸시 → GitHub Actions → ACR에 sha-<커밋 7자리> 이미지
                  └→ k8s/smb/의 태그(API, 워커)를 바꿔 main에 커밋
                              ↓
          ArgoCD(notiflex-smb)가 k8s/smb/를 클러스터에 반영 (prune, selfHeal)
                              ↓
          Argo Rollouts가 실제 요청의 20%를 새 버전으로 보내고 멈춤
                              ↓
          사람이 승인하면 50%(30초) → 80%(30초) → 100%
```

- 배포 방식은 카나리다. Service `notiflex-api`는 옛 버전, `notiflex-api-preview`는 새 버전을 가리키고, Argo Rollouts의 Gateway API 플러그인이 HTTPRoute의 비율을 바꾼다.
- 중단하면 모든 요청이 바로 옛 버전으로 돌아간다. Git에는 새 버전이 남으므로 `git revert`로 맞춘다.
- ArgoCD는 HTTPRoute의 비율 차이를 무시한다. 무시하지 않으면 배포 중에 Git 값으로 되돌린다.
- 새 버전과 옛 버전은 같은 Valkey를 쓴다.
- GitHub Actions는 OIDC로 로그인하고 ACR에 올리는 권한만 있다.

### 무엇이 어디서 적용되는가

| 대상 | 원본 | 적용 방법 |
|------|------|-----------|
| 앱, Service, Gateway, 앱의 알림 규칙 | `k8s/smb/` | ArgoCD (`notiflex-smb`) |
| enterprise의 앱, Service, 자원 상한 | `k8s/enterprise/` | ArgoCD (`notiflex-enterprise`) |
| Kafka, 토픽 | `k8s/kafka/` | ArgoCD (`kafka`). Strimzi가 읽어 Pod와 디스크를 만든다 |
| Valkey(고객별 1대), Prometheus, Grafana, Loki, Fluent Bit, Tempo, Strimzi | `helm-values/` | Helm을 직접 실행 |
| Grafana 대시보드, Loki와 Tempo 데이터소스 | `k8s/monitoring/` | ArgoCD (`monitoring-config`) |
| Key Vault 연결 설정 | `k8s/secrets/` | ID를 채워 `kubectl apply` |
| Valkey의 Secret | Git에 없음 | `kubectl`로 생성 |
| Argo Rollouts 플러그인과 권한 | `k8s/argo-rollouts/` | ArgoCD (`argo-rollouts-config`). ConfigMap이 바뀌면 컨트롤러를 직접 재시작 |
| ArgoCD Application | `argocd/apps/` | ArgoCD (`root-app`) |
| `root-app` | `argocd/root-app.yaml` | `kubectl apply` |
| ArgoCD, Argo Rollouts | 공식 설치 파일 (버전은 `JOURNEY.md`) | `kubectl apply` |
| istiod, Envoy, CSI 드라이버 | AKS 기능 | Azure가 관리 |

클러스터를 새로 만들면 ArgoCD가 맡지 않는 항목은 직접 다시 적용해야 한다.

## 관측

```text
앱 /metrics, 노드, 쿠버네티스 상태 → Prometheus ─┬→ Grafana
Pod 로그 → Fluent Bit → Loki ────────────────────┤
API, 워커의 트레이스 → Tempo ────────────────────┘
                         Prometheus 알림 규칙 → Alertmanager (받을 곳 없음)
```

| 도구 | 역할 | 보관 |
|------|------|------|
| Prometheus | 메트릭 수집과 저장. 앱은 PodMonitor로 Pod를 직접 30초마다 수집 | 10일 또는 6GB, 디스크 8Gi |
| Loki | 로그 저장 | 7일, 디스크 8Gi |
| Fluent Bit | 노드의 Pod 로그를 읽어 Loki로 전송 | |
| Tempo | 트레이스 저장. API와 워커가 OTLP(4317)로 보낸다. 검색에는 최대 약 30초 늦게 나타난다 | 24시간, 디스크 5Gi |
| Grafana | 메트릭, 로그, 트레이스 조회. port-forward로 접속 | |
| Alertmanager | 알림 전달. Slack 등 받을 곳은 연결하지 않음 | |

- 직접 만든 알림은 `PodRestartTooMany` 하나다. 차트의 기본 규칙도 함께 동작하고, CronJob 실패는 그중 `KubeJobFailed`가 잡는다. `PodRestartTooMany`는 `notiflex` 네임스페이스에서 5분 안에 약 3번 이상 재시작하면 울린다.
- 메트릭의 `rollouts_pod_template_hash` 라벨로 새 버전과 옛 버전을 구분한다.
- PodMonitor, ServiceMonitor, PrometheusRule은 `release: kube-prometheus` 라벨이 있어야 읽힌다.

## 네임스페이스

| 네임스페이스 | 워크로드 |
|--------------|----------|
| `notiflex` | notiflex-api x2 (Rollout), notiflex-worker x1, notiflex-healthcheck(CronJob, 5분마다 `/health` 호출), Valkey, Gateway의 Envoy x2 |
| `enterprise` | notiflex-api x2 (Rollout), Valkey |
| `kafka` | Strimzi, Kafka 1대 (디스크 5Gi), Topic Operator |
| `argocd` | ArgoCD |
| `argo-rollouts` | Argo Rollouts 컨트롤러 |
| `monitoring` | Prometheus, Grafana, Alertmanager, Loki, Fluent Bit, Tempo, node-exporter, kube-state-metrics |
| `aks-istio-system` | istiod x2 (Azure가 관리) |
| `kube-system` | AKS 시스템 Pod, Secrets Store CSI Driver (Azure가 관리) |

## 지금 알고 있는 약점

- Kafka가 1대라 복제본이 없고, 인증과 암호화도 없다. 클러스터 안의 Pod는 누구나 접속할 수 있다.
- 워커가 멈추거나 알림이 밀려도(LAG) 알려주지 않는다. API는 계속 202로 답하므로 응답만으로는 알 수 없다.
- 노드가 1대이고 Valkey는 고객마다 1대다. Valkey가 멈추면 `/id`가 멈춘다.
- 네트워크 정책 기능이 꺼져 있어 NetworkPolicy를 만들어도 적용되지 않는다. ArgoCD가 설치한 NetworkPolicy도 마찬가지다.
- Grafana 대시보드와 재시작 알림은 `notiflex`만 본다. `enterprise`는 메트릭만 수집한다.
- 외부 접속이 HTTP뿐이고 인증이 없다.
- 알림이 울려도 받을 곳이 없다.
- Key Vault가 공용 네트워크에서 접속할 수 있는 상태다. 접근은 권한으로만 막는다.
- 카나리 중단은 임시 네임스페이스에서만 시험했고, Valkey 강제 종료는 시험하지 않았다.

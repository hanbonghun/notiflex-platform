# Notiflex Platform

Notiflex는 B2B 알림 SaaS 플랫폼이다. 이 저장소는 앱 코드, 쿠버네티스 매니페스트, CI 파이프라인을 담는다.

## 기술 스택

- 앱: Go 표준 라이브러리 (외부 프레임워크 없음)
- 컨테이너: scratch 베이스 이미지, linux/amd64
- 인프라: AKS Free 티어, 노드 1대
- CI: GitHub Actions (OIDC 로그인, 저장된 키 없음)
- CD: ArgoCD (`argocd` 네임스페이스)
- 모니터링: Prometheus, Grafana (`monitoring` 네임스페이스, Helm으로 설치)
- 로그: Loki, Fluent Bit (`monitoring` 네임스페이스, Helm으로 설치)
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

구독 ID와 테넌트 ID는 적지 않는다. 필요할 때 `az account show`로 읽는다.

## 디렉터리

- `app/`: Go 애플리케이션
- `k8s/smb/`: 쿠버네티스 매니페스트 (앱의 ServiceMonitor와 알림 규칙 포함)
- `k8s/monitoring/`: Grafana 대시보드와 데이터소스 (ArgoCD가 관리하지 않아 `kubectl apply`로 적용)
- `helm-values/`: Helm 차트 설정값
- `.github/workflows/`: CI 파이프라인
- `argocd/`: ArgoCD Application
- `.claude/commands/`: 커스텀 명령 (`/update-docs`)
- `JOURNEY.md`: 실습 진행, 버전, 트러블슈팅 기록

## 배포 흐름

1. `app/` 변경을 `main`에 푸시하면 CI가 이미지를 빌드해 `sha-<커밋 앞 7자리>` 태그로 ACR에 올린다.
2. CI가 `k8s/smb/deployment.yaml`의 태그를 바꿔 `main`에 커밋한다.
3. ArgoCD(`notiflex-smb`)가 `main`의 `k8s/smb/`를 주기적으로 확인해 클러스터에 반영한다. prune과 selfHeal이 켜져 있다.

- `k8s/smb/`의 리소스는 `kubectl`로 직접 고치지 않고 Git으로 바꾼다. 롤백은 `git revert`로 한다.
- CI가 `main`에 커밋하므로 작업 전에 `git pull`을 먼저 한다.
- ServiceMonitor와 PrometheusRule에는 `release: kube-prometheus` 라벨을 붙인다. 없으면 Prometheus가 읽지 않는다.

## 행동 규칙

- 변경하기 전에 현재 상태를 먼저 확인한다.
- 리소스를 만들거나 바꾸거나 지우는 명령은 내용을 설명하고 확인받은 뒤 실행한다.
- 모든 kubectl 명령에 `--context aks-notiflex`를 지정한다.
- 키, 토큰, 비밀번호를 커밋하지 않는다. 이 저장소는 공개 상태다.

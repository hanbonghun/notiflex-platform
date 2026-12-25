# Architecture Decision Records

## ADR-001: 배포 자동화는 ArgoCD (3장)
**시점**: 2026-12 / **결정**: ArgoCD가 Git의 매니페스트를 클러스터에 반영한다. GitHub Actions에서 클러스터로 직접 배포하지 않고, Flux도 쓰지 않는다.
**이유**:
- 웹 화면에서 배포 상태와 Git과의 차이를 바로 확인할 수 있음
- selfHeal로 클러스터를 직접 고쳐도 Git 상태로 되돌아감
- Application CRD로 어떤 Git 경로를 어디에 배포할지 선언적으로 관리
- 자료가 많고 이후 장의 구성과 이어짐

## ADR-002: CI 도구는 GitHub Actions (3장)
**시점**: 2026-12 / **결정**: GitHub Actions가 이미지를 빌드하고 매니페스트의 태그를 바꾼다. 별도 CI 서버는 두지 않는다.
**이유**:
- 저장소가 GitHub에 있어 별도 서버를 설치하고 관리할 필요가 없음
- Azure에 OIDC로 로그인하므로 저장된 키가 없음
- 워크플로 파일 하나로 파이프라인을 정의하고 Git으로 이력을 남김
- 공개 저장소에서는 기본 러너가 무료

## ADR-003: 메트릭은 Prometheus와 Grafana (4장)
**시점**: 2026-12 / **결정**: kube-prometheus-stack을 Helm으로 설치해 클러스터 안에서 운영한다. 유료 SaaS 모니터링은 쓰지 않는다.
**이유**:
- 구독료 없이 운영할 수 있음
- 쿠버네티스 모니터링에 널리 쓰임
- Helm 차트 하나로 맞춰진 버전 조합을 한 번에 설치
- 이후 로그와 트레이스도 Grafana 한 곳에서 볼 수 있음

## ADR-004: 로그는 Loki와 Fluent Bit (4장)
**시점**: 2026-12 / **결정**: Fluent Bit이 노드의 로그를 모아 Loki에 저장한다. 본문 전체를 색인하는 방식(ELK 등)은 쓰지 않는다.
**이유**:
- 라벨만 색인해 자원을 적게 쓰므로 노드 1대에서도 운영할 수 있음
- 이미 설치한 Grafana에서 메트릭과 로그를 함께 조회
- Fluent Bit은 요청 메모리가 64Mi로 가벼워 노드마다 띄우는 부담이 작음

## ADR-005: 알림은 PrometheusRule과 Alertmanager (4장)
**시점**: 2026-12 / **결정**: 알림 규칙은 PrometheusRule로 Git에 두고 Alertmanager로 전달한다. Loki ruler와 Grafana Alerting은 쓰지 않는다.
**이유**:
- 규칙을 Git에 두고 ArgoCD로 반영하므로 변경 이력이 남음
- 메트릭 스택과 함께 설치되어 추가 설치가 없음
- 묶기, 억제, 받을 곳 나누기를 Alertmanager에서 설정할 수 있음

## ADR-006: 외부 진입점은 Gateway API (5장)
**시점**: 2026-12 / **결정**: AKS 애플리케이션 라우팅의 Gateway API로 외부 진입점을 만든다. Ingress, Istio 서비스 메시 애드온, Application Gateway for Containers는 쓰지 않는다.
**이유**:
- 쿠버네티스가 권장하는 표준. Ingress API는 기능 추가가 멈췄고 ingress-nginx는 유지보수가 끝남
- 설치와 관리를 AKS가 맡아 컨트롤러를 직접 운영하지 않음
- Gateway(입구)와 HTTPRoute(경로)가 나뉘어 담당과 권한을 따로 줄 수 있음
- 비율에 따른 트래픽 분배가 표준에 있어 카나리로 넓힐 수 있음

**감수한 점**: 책의 GKE와 달리 istiod와 Envoy가 노드에서 실행되어 CPU requests 1200m을 차지한다.

## ADR-007: 무중단 배포는 Blue/Green (5장)
**시점**: 2026-12 / **결정**: Argo Rollouts의 Blue/Green으로 배포하고 사람이 승인해야 전환한다. 기본 롤링 업데이트와 자동 승격은 쓰지 않는다.
**이유**:
- 롤링 업데이트는 배포와 검증이 나뉘지 않아 `/health`만 통과하면 끝까지 배포됨
- 새 버전을 미리보기 Service로 확인한 뒤 전환하고, 5분 안에는 남아 있는 옛 버전으로 되돌릴 수 있음
- Pod 2개 규모라 배포 중 두 배로 띄우는 부담이 작음
- Rollout도 YAML이라 CI와 ArgoCD 흐름을 그대로 쓰고, 카나리로 바꿀 때도 같은 CRD를 사용

**감수한 점**: 메트릭으로 정상 여부를 자동 판단하지 않으므로 배포할 때마다 사람의 확인이 필요하다.

# 온보딩 가이드

Notiflex 플랫폼에 처음 합류한 엔지니어를 위한 안내다. 2026-12-25의 저장소와 클러스터를 기준으로 썼다. 자세한 내용은 옮겨 적지 않고 원본 문서로 연결한다.

## 한눈에 보기

Notiflex는 B2B 알림 SaaS다. 지금은 학습용 환경이라 노드 1대에서 전부 실행하고, 알림은 실제로 발송하지 않고 로그만 남긴다.

```text
/id             → API → Valkey (번호 생성)
/notifications  → API → Kafka → 워커 (외부에는 공개하지 않음)
```

고객은 `notiflex`와 `enterprise` 네임스페이스로 나눈다.

## 읽는 순서

1. `CLAUDE.md`: 작업 규칙. 사람도 똑같이 지킨다.
2. `claude-context/architecture.md`: 지금 구성과 연결, 알려진 약점
3. `docs/architecture-decisions.md`: 왜 이렇게 만들었는지
4. `JOURNEY.md`: 버전과 겪었던 문제

## 준비

- 도구: `az`, `kubectl`, `helm`, `docker`, `gh`
- 권한: 리소스 그룹 `rg-notiflex`와 GitHub 저장소 접근 권한은 관리자에게 요청한다.

```bash
az aks get-credentials -g rg-notiflex -n notiflex-cluster --context aks-notiflex
```

클러스터는 비용 때문에 꺼져 있을 수 있다. 켜기 전에 관리자에게 확인한다.

```bash
az aks show -g rg-notiflex -n notiflex-cluster --query powerState.code -o tsv
```

## 첫날 해 볼 것

바꾸지 않고 보기만 하는 명령이다.

```bash
kubectl --context aks-notiflex -n argocd get app
```

모두 `Synced`, `Healthy`여야 한다. `notiflex-smb`가 `Suspended`면 새 버전이 승인을 기다리는 중이다.

```bash
kubectl --context aks-notiflex -n notiflex get rollout,deploy,cronjob,pods
```

앱의 테스트를 돌린다. Go를 설치하지 않아도 된다.

```bash
docker run --rm -v "$PWD/app:/src" -w /src golang:1.26-alpine go test ./...
```

## 저장소 구조

| 위치 | 내용 | 바꾸면 |
|------|------|--------|
| `app/` | API와 워커 (같은 이미지) | CI가 빌드하고 카나리 배포가 시작된다 |
| `k8s/`, `argocd/apps/` | 클러스터에 띄울 것 | ArgoCD가 몇 분 안에 반영한다. `k8s/secrets/`만 직접 적용한다 |
| `helm-values/` | Helm으로 설치한 도구의 설정 | 자동으로 반영되지 않는다. `helm upgrade`를 직접 실행한다 |
| `command-guardrails/` | 위험한 작업의 절차 | |

## 배포하기

1. `git pull`을 먼저 한다. CI도 `main`에 커밋한다.
2. `app/`을 고치고 테스트한 뒤 `main`에 푸시한다.
3. CI가 이미지를 만들고 태그를 커밋하면 새 API가 요청의 20%를 받고 멈춘다. **워커는 이때 바로 새 버전으로 바뀐다.**
4. 로그, 메트릭, 트레이스로 새 버전을 확인한다.
5. 괜찮으면 승인한다. 50%, 80%를 거쳐 100%가 된다.

   ```bash
   kubectl --context aks-notiflex -n notiflex patch rollout notiflex-api --subresource=status --type=merge -p '{"status":{"pauseConditions":null}}'
   ```

6. 문제가 있으면 중단한다. 요청은 옛 버전으로 돌아가고, 이어서 `git revert`로 Git도 되돌린다.

   ```bash
   kubectl --context aks-notiflex -n notiflex patch rollout notiflex-api --subresource=status --type=merge -p '{"status":{"abort":true}}'
   ```

`enterprise`는 자동으로 바뀌지 않는다. `notiflex`에서 확인한 태그를 `k8s/enterprise/rollout.yaml`에 직접 적는다.

## 문제가 생겼을 때

Grafana에서 메트릭, 로그, 트레이스를 함께 본다. 아래 명령을 켜 둔 채 `http://localhost:3000`으로 접속한다. 비밀번호는 관리자에게 받는다.

```bash
kubectl --context aks-notiflex -n monitoring port-forward svc/kube-prometheus-grafana 3000:80
```

| 궁금한 것 | 볼 곳 |
|-----------|-------|
| 요청 수와 오류 | Prometheus의 `http_requests_total` |
| 무슨 일이 있었는지 | Loki에서 `{namespace="notiflex"}` |
| 어느 구간이 느린지 | Tempo. 로그의 `trace_id`로 찾는다. 검색에는 최대 약 30초 늦게 나온다 |

자주 만나는 상황이다. 더 많은 사례는 `JOURNEY.md`의 트러블슈팅 이력에 있다.

| 증상 | 먼저 볼 것 |
|------|------------|
| 배포했는데 그대로다 | Rollout이 `Paused`인지. 승인을 기다리는 중일 수 있다 |
| `kubectl`로 고쳤는데 되돌아간다 | ArgoCD가 Git 상태로 되돌린 것이다. Git을 고친다 |
| `/id`만 503이다 | Valkey |
| `/notifications`만 503이다 | Kafka |
| 202인데 알림이 처리되지 않는다 | 워커와 `LAG`. 확인 명령은 `command-guardrails/kafka-topic-delete.md`의 사전 확인에 있다 |
| 새 Pod가 `Pending`이다 | 노드의 CPU 예약. 노드를 늘릴 수 없어 여유가 적다 |

## 하지 말 것

- 키, 토큰, 비밀번호, 구독 ID, 테넌트 ID, 공인 IP를 커밋하지 않는다. 저장소가 공개 상태다.
- 토픽, 네임스페이스, PVC를 바로 지우지 않는다. 디스크가 함께 지워질 수 있다. `command-guardrails/`의 절차를 따른다.
- `/metrics`와 `/notifications`를 외부에 열지 않는다. 인증이 없다.

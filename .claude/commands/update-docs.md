---
description: 저장소 문서의 추가와 변경을 감지해 현재 작업 기준으로 갱신하고 커밋
argument-hint: "[장 번호, 예: 3장]"
---

# /update-docs

각 장의 마지막에 실행한다. 대상 장: $ARGUMENTS (비어 있으면 `JOURNEY.md`와 커밋 기록으로 판단한다)

문서 목록을 고정하지 않고 실행할 때마다 저장소에서 찾는다. 이후 장에서 새 문서가 생겨도 이 파일은 고치지 않는다.

## 1. 작업 내용 파악

```bash
git status --short -uall
git log --oneline --grep='^docs(update-docs)' -1   # 지난 실행. 없으면 전체 기록이 대상
git log --stat <지난 실행 커밋>..HEAD
git diff HEAD
```

커밋 기록, 커밋하지 않은 변경, 이번 대화를 함께 보고 도입한 도구, 바뀐 설정, 결정 사항을 정리한다.

## 2. 문서 감지

```bash
git ls-files --cached --others --exclude-standard -- '*.md' ':!.claude'
```

- **신규**: 추적되지 않거나 지난 실행 이후 추가된 문서. 내용이 현재 상태와 맞는지 확인하고 커밋에 포함한다.
- **기존**: 1의 내용 때문에 틀려졌거나 빠진 부분이 있는 문서만 고친다.

아래 표에 있는 문서는 그 규칙을 따른다. 표에 없는 문서는 제목과 도입부에서 목적과 형식을 읽고 그 형식대로 갱신한다. 없는 문서는 건너뛰고 새로 만들지 않는다.

| 문서 | 도입 | 갱신 내용 |
|------|------|-----------|
| `JOURNEY.md` | 2장 | 아래 "JOURNEY.md" |
| `CLAUDE.md` | 2장 | 규칙, 디렉터리, 설정값이 바뀐 경우만 |
| `docs/architecture-decisions.md` | 5장 | 아래 "ADR" |
| `claude-context/` | 6장 | 노드풀, 네임스페이스, 컴포넌트 변경을 반영하고 맨 위의 "N장 완료 시점"도 고친다 |
| `command-guardrails/` | 8장 | 위험 명령의 대상이나 절차가 바뀐 경우 |

## 3. 갱신

버전과 리소스는 추측하지 않고 조회한 값만 적는다. 클러스터가 중지되어 조회할 수 없으면 기존 값을 두고 사용자에게 알린다. 조회 때문에 클러스터를 시작하지 않는다.

### JOURNEY.md

- **진행 현황**: 실제로 완료한 서브챕터만 ⬜ → ✅로 바꾸고 완료일(YYYY-MM-DD)을 적는다. 확인하지 못한 항목은 ⬜로 두고 알린다.
- **도구 선택 기록**: 이번 장의 결정을 한 줄씩 빠짐없이 추가한다. ADR의 원본이므로 빠지면 번호가 어긋난다. 도구 비교가 아닌 구조 결정(멀티테넌시, CronJob 등)도 적는다.
  - 3장 ADR-001~002: ArgoCD, GitHub Actions
  - 4장 ADR-003~005: Prometheus+Grafana, Loki+Fluent Bit, PrometheusRule+Alertmanager
  - 5장 ADR-006~007: Gateway API, Blue/Green
  - 2~3장 보강 ADR-008~010: AKS 노드 1대, scratch 이미지, 저장소 공개
  - 6장 ADR-011~013: Valkey, Key Vault CSI, Canary
  - 7장 ADR-014~016: 노드풀 분리 여부, App of Apps, 멀티테넌시
  - 8장 ADR-017~019: Kafka, Tempo, CronJob
  - 실제 선택이 위와 다르면 실제 선택을 적는다.
- **현재 버전**: 설치하거나 바뀐 컴포넌트를 조회해 채운다.
  ```bash
  kubectl --context aks-notiflex get deploy,sts,ds -A -o custom-columns='NS:.metadata.namespace,NAME:.metadata.name,IMAGE:.spec.template.spec.containers[*].image'
  kubectl --context aks-notiflex get rollout -A -o custom-columns='NS:.metadata.namespace,NAME:.metadata.name,IMAGE:.spec.template.spec.containers[*].image'   # 5장 이후
  kubectl --context aks-notiflex get kafka -n kafka -o jsonpath='{.items[0].spec.kafka.version}'   # 8장 이후
  ```
- **현재 리소스**: `kubectl --context aks-notiflex get nodes -L kubernetes.azure.com/agentpool,node.kubernetes.io/instance-type`
- **트러블슈팅 이력**: 가이드에 없던 문제를 겪었으면 원인과 해결을 적는다.

### ADR

`JOURNEY.md`의 도구 선택 기록 중 아직 ADR이 없는 결정을 모두 추가한다. 번호는 마지막 번호 다음부터 이어 매기고 파일 **끝**에 붙인다. 이유는 한 줄로 합치지 않고 3~4개 항목으로 쓴다.

```markdown
## ADR-NNN: 짧은 결정 제목 (N장)
**시점**: YYYY-MM / **결정**: 무엇을 채택하고 무엇을 안 쓰는지 한 문장
**이유**:
- 가장 결정적인 근거
- 이유 2
- 이유 3
```

추가한 뒤 `grep '^## ADR-' docs/architecture-decisions.md`로 번호가 오름차순인지 확인한다.

## 4. 커밋

1. `git diff`로 바꾼 내용을 다시 읽는다. 구독 ID, 테넌트 ID, 키, 토큰, 비밀번호, 공인 IP가 있으면 지운다.
2. 2에서 찾은 문서만 경로를 지정해 스테이징한다. `git add .`는 쓰지 않는다. 문서가 아닌 변경이 남아 있으면 커밋하지 않고 알린다.
3. 바뀐 문서가 없으면 빈 커밋을 만들지 않고 끝낸다.
4. 메시지 첫 줄은 `docs(update-docs): N장 <요약>`으로 쓴다. 다음 실행이 이 접두어로 시작점을 찾는다.
5. 푸시는 하지 않는다. 사용자가 요청하면 한다.

마지막으로 신규 문서, 고친 문서, 확인하지 못한 항목을 나눠 보고한다.

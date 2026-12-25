# Kafka 토픽 삭제

토픽을 지우면 쌓인 메시지도 사라지고 되돌릴 수 없다. 아래는 `notifications` 기준이다.

## 사전 확인

1. 지우는 이유와 토픽 이름을 사용자에게 다시 확인한다.
2. 누가 쓰는지 찾는다. 보내는 쪽은 `notiflex-api`, 읽는 쪽은 `notiflex-worker`다.

   ```bash
   grep -rnE 'KAFKA_BROKER|notifications' app k8s
   ```

3. 처리하지 않은 메시지가 있는지 `LAG`을 본다. 쓰고 있는 그룹은 모두 0이어야 한다. `has no active members`로 나오는 그룹은 잠시 멈춘 것일 수도 있으니 무엇인지 확인한다. `install-test`는 설치할 때 쓴 시험용이라 무시한다.

   ```bash
   kubectl --context aks-notiflex -n kafka exec notiflex-kafka-main-0 -c kafka -- bin/kafka-consumer-groups.sh --bootstrap-server localhost:9092 --describe --all-groups
   ```

## 실행

1. 보내는 쪽을 먼저 멈춘다. `k8s/smb/rollout.yaml`에서 `KAFKA_BROKER`를 지우고 푸시하면 `/notifications`가 닫힌다. 카나리를 100%까지 승인해야 옛 Pod도 멈춘다.
2. 워커가 남은 메시지를 처리해 `notiflex-worker`의 `LAG`이 모두 0이 될 때까지 기다린다.
3. 읽는 쪽을 멈춘다. `k8s/smb/worker.yaml`을 지우고 푸시한다.
4. `k8s/kafka/topic.yaml`을 지우고 푸시한다. 토픽에는 `Prune=false`가 있어 이것만으로는 지워지지 않는다. 파일을 남겨 두고 5를 먼저 하면 ArgoCD가 빈 토픽을 다시 만든다.
5. **사용자가 직접** 토픽을 지운다. 되돌릴 수 없는 단계이고, Claude Code에서는 `kubectl delete`가 막혀 있다.

   ```bash
   kubectl --context aks-notiflex -n kafka delete kafkatopic notifications
   ```

## 사후 검증

1. 토픽이 없는지 확인한다. Kafka 안에도 없어야 한다.

   ```bash
   kubectl --context aks-notiflex -n kafka get kafkatopic
   ```

   ```bash
   kubectl --context aks-notiflex -n kafka exec notiflex-kafka-main-0 -c kafka -- bin/kafka-topics.sh --bootstrap-server localhost:9092 --list
   ```

2. ArgoCD의 `kafka`와 `notiflex-smb`가 `Synced`인지 확인한다.
3. API 로그에 `알림 접수 실패`가 없고 `/id`가 정상인지 확인한다.

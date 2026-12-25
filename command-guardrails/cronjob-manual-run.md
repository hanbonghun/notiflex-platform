# CronJob 수동 실행

정해진 시각을 기다리지 않고 한 번 실행한다. 아래는 `notiflex-healthcheck` 기준이다.

## 사전 확인

1. 무엇을 하는 작업인지 매니페스트를 읽는다. 데이터를 바꾸거나 외부로 보내는 작업이면 두 번 실행해도 괜찮은지 사용자에게 확인한다. `notiflex-healthcheck`는 `/health`를 읽기만 한다.
2. 지금 실행 중인 Job이 없고 다음 정기 실행이 가깝지 않은지 본다. `concurrencyPolicy: Forbid`는 정기 실행에만 적용되어 수동 실행이 겹치는 것을 막지 않는다.

   ```bash
   kubectl --context aks-notiflex -n notiflex get cronjob,job
   ```

## 실행

1. CronJob의 내용으로 Job을 하나 만든다. 이름이 이미 있으면 다른 이름을 쓴다.

   ```bash
   kubectl --context aks-notiflex -n notiflex create job healthcheck-manual --from=cronjob/notiflex-healthcheck
   ```

2. 끝날 때까지 기다린다. 시간이 초과되면 3의 로그와 `describe job`을 본다.

   ```bash
   kubectl --context aks-notiflex -n notiflex wait job/healthcheck-manual --for=condition=Complete --timeout=60s
   ```

3. 로그를 본다.

   ```bash
   kubectl --context aks-notiflex -n notiflex logs job/healthcheck-manual
   ```

## 사후 검증

1. Job이 `Complete`이고 로그에 `HTTP 200`이 있는지 확인한다.
2. 실패했으면 다시 실행하기 전에 로그로 원인을 찾는다. 실패한 Job이 15분 넘게 남아 있으면 `KubeJobFailed` 알림이 울린다.
3. 끝난 Job은 `ttlSecondsAfterFinished`에 따라 1시간 뒤 지워지므로 직접 지우지 않는다. 이 설정이 없는 CronJob이면 사용자가 지운다.

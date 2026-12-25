# 고객(테넌트) 네임스페이스 삭제

네임스페이스를 지우면 그 안의 Valkey 디스크까지 지워지고 되돌릴 수 없다. 아래는 `enterprise` 기준이다. `notiflex`에는 Gateway와 워커도 있어 이 절차로 지우지 않는다.

## 사전 확인

1. 고객 이름을 사용자에게 다시 확인하고, 데이터를 보관해야 하는지 묻는다. 디스크의 회수 정책이 `Delete`라 PVC가 지워지면 Azure 디스크도 지워진다. 보관해야 하면 백업을 마칠 때까지 진행하지 않는다.
2. 무엇이 있는지 모두 적어 둔다. `get all`에는 PVC, Secret, Rollout이 나오지 않는다.

   ```bash
   kubectl --context aks-notiflex -n enterprise get all,pvc,secret,configmap,rollout,podmonitor,secretproviderclass,serviceaccount,resourcequota,limitrange
   ```

   ```bash
   helm --kube-context aks-notiflex -n enterprise list
   ```

3. 다른 곳에서 이 네임스페이스를 쓰는지 찾는다. `k8s/enterprise/`, `k8s/secrets/enterprise-secret-provider-class.yaml`, `argocd/apps/notiflex-enterprise.yaml` 말고 나오는 설정이 있으면 먼저 정리한다.

   ```bash
   grep -rn enterprise k8s argocd helm-values app
   ```

4. 고객의 요청이 더 들어오지 않는지 로그로 확인한다.

## 실행

순서가 중요하다. Application에 정리 설정(finalizer)이 없어, Application부터 지우면 Pod와 Service가 관리되지 않은 채 남는다.

1. `k8s/enterprise/`에서 `namespace.yaml`만 남기고 지운 뒤 푸시한다. ArgoCD가 앱을 정리할 때까지 기다린다. 네임스페이스에는 `Prune=false`가 있어 남는다.
2. `argocd/apps/notiflex-enterprise.yaml`과 `k8s/enterprise/namespace.yaml`을 지우고 푸시한다. `root-app`이 Application을 지운다.
3. 여기부터 되돌릴 수 없다. 사전 확인의 목록과 비교해 남은 것을 사용자에게 보여주고 다시 확인받는다.
4. **사용자가 직접** 실행한다. Claude Code에서는 `kubectl delete`가 막혀 있다.

   ```bash
   helm --kube-context aks-notiflex -n enterprise uninstall valkey
   ```

   ```bash
   kubectl --context aks-notiflex delete namespace enterprise
   ```

5. Azure에 남은 것은 **사용자가 직접** 지운다. 관리 ID `id-notiflex-enterprise`와 Key Vault 비밀번호 `enterprise-valkey-password`다. 이름이 비슷한 `id-notiflex-api`와 `valkey-password`는 `notiflex`가 쓰므로 지우지 않는다.
6. `k8s/secrets/enterprise-secret-provider-class.yaml`을 지우고, `CLAUDE.md`와 `claude-context/architecture.md`에서 고객 내용을 뺀다.

## 사후 검증

1. 네임스페이스와 디스크가 없는지 확인한다. 네임스페이스가 `Terminating`에서 멈추면 finalizer를 강제로 지우지 말고 `describe`로 원인을 찾는다.

   ```bash
   kubectl --context aks-notiflex get namespace,pv
   ```

2. ArgoCD에 `notiflex-enterprise`가 없고 나머지 앱이 `Synced`, `Healthy`인지 확인한다.

   ```bash
   kubectl --context aks-notiflex -n argocd get app
   ```

3. `notiflex`의 `/id`가 정상이고 번호가 이어지는지 확인한다.

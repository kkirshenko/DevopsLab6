# Лабораторная работа №11 — Kubernetes, вариант 5

Приложение: REST/gRPC-сервис ресторанов из корня репозитория (лабораторная №6).
Индивидуальное задание варианта 5: Service типа NodePort.

> Важно: `labs/lab9` содержит отдельный сервис цитат. Для этой лабораторной
> используется приложение ресторанов из `cmd/server` и корневой `Dockerfile`.

## Файлы

- `kind-config.yaml` — локальный кластер kind с пробросом NodePort 30080 на localhost:30080.
- `deployment.yaml` — Deployment с двумя репликами, readinessProbe, livenessProbe и ресурсами.
- `service.yaml` — базовый Service типа ClusterIP для общего задания.
- `service-nodeport.yaml` — вариант 5: переключение того же Service на NodePort 30080.

## Предварительные требования (Windows PowerShell)

Установлены и доступны в PATH: Docker Desktop, kubectl и kind.

Проверка:

```powershell
docker version
kubectl version --client
kind version
```

## 1. Сборка приложения и создание кластера

Из корня репозитория:

```powershell
docker build -t restaurant-service:1.0.0 -f Dockerfile .
kind create cluster --name devops-lab11 --config labs/lab11/kind-config.yaml
kubectl cluster-info
kubectl get nodes -o wide
```

Узел должен перейти в состояние Ready.

Если кластер с таким именем уже существует, не создавайте второй с тем же именем. Проверьте его: `kind get clusters`. Чтобы применить port mapping из kind-config.yaml, конфигурация должна быть задана при создании кластера.

## 2. Загрузка образа в kind

```powershell
kind load docker-image restaurant-service:1.0.0 --name devops-lab11
```

Проверить, что образ загружен, можно командой:

```powershell
docker exec devops-lab11-control-plane crictl images
```

## 3. Deployment: две реплики и probes

```powershell
kubectl apply -f labs/lab11/deployment.yaml
kubectl get deployments
kubectl get pods -o wide
kubectl rollout status deployment/restaurant-service
```

Ожидается две готовые реплики. Readiness и liveness используют существующий HTTP endpoint приложения `GET /health`.

## 4. Service ClusterIP и port-forward

Сначала применить базовый Service:

```powershell
kubectl apply -f labs/lab11/service.yaml
kubectl get services
```

Откройте отдельное окно PowerShell и запустите туннель:

```powershell
kubectl port-forward svc/restaurant-service 8080:80
```

В другом окне:

```powershell
curl.exe http://localhost:8080/health
```

Ожидаемый ответ: `ok`. Остановить port-forward можно через Ctrl+C.

## 5. Масштабирование

Увеличить число реплик до четырёх:

```powershell
kubectl scale deployment/restaurant-service --replicas=4
kubectl get pods
kubectl get deployment restaurant-service
```

После проверки вернуть две реплики:

```powershell
kubectl scale deployment/restaurant-service --replicas=2
kubectl get pods
```

Deployment создаёт дополнительные Pod при увеличении replicas и удаляет лишние при уменьшении.

## 6. Rolling update и rollback

Собрать новый тег приложения из корня репозитория и загрузить его в kind:

```powershell
docker build -t restaurant-service:1.1.0 -f Dockerfile .
kind load docker-image restaurant-service:1.1.0 --name devops-lab11
kubectl set image deployment/restaurant-service app=restaurant-service:1.1.0
kubectl rollout status deployment/restaurant-service
kubectl get pods
kubectl rollout history deployment/restaurant-service
```

Откатить предыдущую ревизию:

```powershell
kubectl rollout undo deployment/restaurant-service
kubectl rollout status deployment/restaurant-service
kubectl get deployment restaurant-service -o wide
```

В этом упражнении теги 1.0.0 и 1.1.0 собираются из одного состояния исходного кода; это демонстрация механизма смены версии образа и отката Kubernetes, а не функционального изменения API.

## 7. Диагностика ImagePullBackOff

Намеренно задать несуществующий тег:

```powershell
kubectl set image deployment/restaurant-service app=restaurant-service:does-not-exist
kubectl get pods -w
```

Дождаться `ErrImagePull` или `ImagePullBackOff`, остановить watch через Ctrl+C, получить имя проблемного Pod:

```powershell
kubectl get pods
```

Подставить имя Pod из вывода:

```powershell
kubectl describe pod <ИМЯ_POD>
kubectl get events --sort-by=.lastTimestamp
```

В Events будет причина невозможности загрузить образ. Восстановить правильную версию:

```powershell
kubectl set image deployment/restaurant-service app=restaurant-service:1.0.0
kubectl rollout status deployment/restaurant-service
kubectl get pods
```

## 8. Самостоятельное восстановление Pod

Удалить один Pod, принадлежащий Deployment:

```powershell
$pod = kubectl get pods -l app=restaurant-service -o jsonpath='{.items[0].metadata.name}'
kubectl delete pod $pod
kubectl get pods -w
```

Deployment автоматически создаст новый Pod, чтобы вернуть желаемое число реплик к двум.

## 9. Индивидуальное задание варианта 5: NodePort

Изменить Service с ClusterIP на NodePort:

```powershell
kubectl apply -f labs/lab11/service-nodeport.yaml
kubectl get service restaurant-service
kubectl get nodes -o wide
```

В колонке PORT(S) должен быть порт вида `80:30080/TCP`. В kind конфигурация пробрасывает порт узла 30080 на порт Windows localhost:30080.

Проверить доступ с хоста:

```powershell
curl.exe http://localhost:30080/health
```

Ожидаемый ответ: `ok`. Если кластер запущен в Minikube вместо kind, используйте `minikube ip` и обращайтесь к `http://<MINIKUBE_IP>:30080/health`.

## 10. Диагностика

```powershell
kubectl get all
kubectl get events --sort-by=.lastTimestamp
kubectl logs deployment/restaurant-service
kubectl describe deployment restaurant-service
kubectl describe pods -l app=restaurant-service
kubectl get service restaurant-service -o yaml
```

## 11. Очистка

Сначала сохраните скриншоты и выводы команд для отчёта. Затем:

```powershell
kubectl delete -f labs/lab11/service-nodeport.yaml
kubectl delete -f labs/lab11/service.yaml --ignore-not-found
kubectl delete -f labs/lab11/deployment.yaml
kind delete cluster --name devops-lab11
```

Удаление кластера kind удалит все учебные Kubernetes-ресурсы внутри него.

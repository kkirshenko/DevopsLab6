# Отчёт по лабораторной работе №11

## Введение в Kubernetes: оркестрация контейнеров — вариант 5

### Цель работы

Изучить основные объекты Kubernetes (Pod, Deployment, Service), развернуть
приложение в локальном кластере, выполнить масштабирование, rolling update,
rollback, диагностику ошибок и проверить автоматическое восстановление Pod.

### Индивидуальное задание

Вариант 5 — приложение «Рестораны» из лабораторной работы №6. Изменить тип
Service на NodePort, получить IP узла и назначенный порт и проверить доступ
к приложению.

### Используемое приложение и образ

Используется REST/gRPC-сервис ресторанов из корня репозитория:
- точка входа: `cmd/server/main.go`;
- HTTP API: порт 8080;
- health endpoint: `GET /health`;
- образ собирается корневым Dockerfile из контекста репозитория.

Каталог `labs/lab9` содержит отдельный учебный сервис цитат и для этой
работы не используется.

### Подготовленные файлы

- `labs/lab11/kind-config.yaml` — конфигурация локального kind-кластера и проброс NodePort 30080 на localhost.
- `labs/lab11/deployment.yaml` — Deployment с двумя репликами, readinessProbe, livenessProbe и requests/limits.
- `labs/lab11/service.yaml` — Service ClusterIP для общего задания.
- `labs/lab11/service-nodeport.yaml` — Service NodePort для индивидуального задания варианта 5.
- `labs/lab11/README.md` — команды выполнения работы в PowerShell.

### Задание 1. Развёртывание в Kubernetes

Сборка образа и загрузка в kind:

```powershell
docker build -t restaurant-service:1.0.0 -f Dockerfile .
kind create cluster --name devops-lab11 --config labs/lab11/kind-config.yaml
kubectl get nodes -o wide
kind load docker-image restaurant-service:1.0.0 --name devops-lab11
kubectl apply -f labs/lab11/deployment.yaml
kubectl get deployments
kubectl get pods -o wide
kubectl rollout status deployment/restaurant-service
```

Deployment поддерживает две реплики. ReadinessProbe проверяет готовность
принимать HTTP-трафик, livenessProbe проверяет жизнеспособность процесса.
Обе пробы обращаются к `/health` на порту 8080. Пока readinessProbe не
успешна, Pod не включается в endpoints Service; при устойчивом отказе
livenessProbe Kubernetes перезапускает контейнер.

Фактический результат: заполнить после выполнения команд (количество Ready
Pod, состояние узла и снимок экрана).

### Задание 2. Service и доступ через port-forward

```powershell
kubectl apply -f labs/lab11/service.yaml
kubectl get services
kubectl port-forward svc/restaurant-service 8080:80
curl.exe http://localhost:8080/health
```

Service типа ClusterIP предоставляет стабильную внутреннюю точку доступа
к Pod по метке `app: restaurant-service`. Port-forward временно
перенаправляет порт локального компьютера на Service.

Фактический результат: указать ответ HTTP-запроса и приложить снимок.

### Задание 3. Масштабирование

```powershell
kubectl scale deployment/restaurant-service --replicas=4
kubectl get pods
kubectl scale deployment/restaurant-service --replicas=2
kubectl get pods
```

При увеличении replicas контроллер Deployment создаёт дополнительные Pod,
пока фактическое количество не достигнет четырёх. При уменьшении до двух
лишние Pod завершаются. Deployment поддерживает заданное желаемое состояние.

Фактический результат: записать число Pod после каждого изменения.

### Задание 4. Rolling update и rollback

```powershell
docker build -t restaurant-service:1.1.0 -f Dockerfile .
kind load docker-image restaurant-service:1.1.0 --name devops-lab11
kubectl set image deployment/restaurant-service app=restaurant-service:1.1.0
kubectl rollout status deployment/restaurant-service
kubectl rollout history deployment/restaurant-service
kubectl rollout undo deployment/restaurant-service
kubectl rollout status deployment/restaurant-service
```

Rolling update с параметрами `maxSurge: 1` и `maxUnavailable: 0`
создаёт новый Pod до удаления старого и ожидает его готовности. Поэтому
при успешной readinessProbe доступность приложения сохраняется во время
обновления. Команда rollout undo возвращает предыдущую ревизию Deployment.

В рамках учебного упражнения теги 1.0.0 и 1.1.0 собираются из одного
состояния исходного кода: демонстрируется механизм обновления образа и
отката, а не изменение бизнес-функциональности.

Фактический результат: зафиксировать завершение rollout, историю ревизий
и образ после rollback.

### Задание 5. Диагностика ошибок

```powershell
kubectl set image deployment/restaurant-service app=restaurant-service:does-not-exist
kubectl get pods
kubectl describe pod <ИМЯ_POD>
kubectl get events --sort-by=.lastTimestamp
kubectl set image deployment/restaurant-service app=restaurant-service:1.0.0
kubectl rollout status deployment/restaurant-service
kubectl get pods
```

При указании несуществующего образа Pod переходит в ErrImagePull или
ImagePullBackOff. В выводе `kubectl describe pod`, в секции Events,
находится причина ошибки. После возврата корректного тега Deployment
создаёт работоспособные Pod.

Фактический результат: вставить реальную причину из Events и снимки до
и после исправления.

### Задание 6. Самостоятельное восстановление

```powershell
$pod = kubectl get pods -l app=restaurant-service -o jsonpath='{.items[0].metadata.name}'
kubectl delete pod $pod
kubectl get pods -w
```

Удалённый Pod не является желаемым состоянием Deployment. Контроллер
обнаруживает, что реплик стало меньше двух, и создаёт замену. Это
демонстрирует принцип desired state: Kubernetes непрерывно приводит
фактическое состояние к описанному в Deployment.

Фактический результат: указать имя удалённого Pod и имя созданного взамен.

### Задание 7. Индивидуальное задание — NodePort (вариант 5)

После проверки ClusterIP Service изменяется на NodePort:

```powershell
kubectl apply -f labs/lab11/service-nodeport.yaml
kubectl get service restaurant-service
kubectl get nodes -o wide
curl.exe http://localhost:30080/health
```

Service использует порт 80 и перенаправляет трафик на порт 8080 контейнера.
NodePort 30080 открыт на узле Kubernetes. Конфигурация kind дополнительно
пробрасывает порт 30080 узла на localhost Windows.

Фактический результат: указать внутренний IP узла из `kubectl get nodes -o wide`,
NodePort из `kubectl get service` и результат запроса `/health`.
Для kind доступ с хоста проверяется через localhost:30080; при Minikube
можно использовать IP узла, полученный командой `minikube ip`.

### Диагностика и очистка

```powershell
kubectl get all
kubectl get events --sort-by=.lastTimestamp
kubectl logs deployment/restaurant-service
kubectl describe deployment restaurant-service
kubectl describe pods -l app=restaurant-service
```

После сохранения доказательств ресурсы удаляются:

```powershell
kubectl delete -f labs/lab11/service-nodeport.yaml
kubectl delete -f labs/lab11/service.yaml --ignore-not-found
kubectl delete -f labs/lab11/deployment.yaml
kind delete cluster --name devops-lab11
```

### Вывод

Подготовлены Kubernetes-манифесты для развертывания REST-сервиса ресторанов
с двумя репликами, проверками готовности и жизнеспособности, ограничениями
ресурсов, масштабированием и rolling update. Реализованы отдельные манифесты
ClusterIP и NodePort; NodePort 30080 предназначен для индивидуального задания
варианта 5. Экспериментальные результаты и скриншоты необходимо добавить
после фактического запуска кластера на локальной машине.

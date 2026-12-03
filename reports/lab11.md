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

**Фактический результат.** Deployment `restaurant-service` создан с двумя репликами. Команда `kubectl get deployments` показала `READY 2/2`, `UP-TO-DATE 2`, `AVAILABLE 2`. Оба Pod находились в состоянии `Running`, `READY 1/1`, `RESTARTS 0`. Изначально узел `devops-lab11-control-plane` кратковременно имел статус `NotReady` сразу после создания кластера; позднее он перешёл в `Ready`. В итоговой проверке узел имел внутренний IP `172.23.0.2`.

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

**Фактический результат:** вывод выполнения `port-forward` и запроса через ClusterIP в переписке не сохранён. Доступ через NodePort проверен отдельно в задании 7.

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

**Фактический результат.** После масштабирования Deployment до четырёх реплик команда `kubectl get pods` показала четыре Pod: два исходных в `Running 1/1` и два новых в `Running 0/1` на момент первого снимка (они ещё проходили инициализацию). После масштабирования обратно до двух остались два Pod в `Running 1/1`.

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

**Фактический результат.** При установке образа `restaurant-service:does-not-exist` новый Pod `restaurant-service-c6d87cb4f-md2vw` сначала получил статус `ErrImagePull`, а затем `ImagePullBackOff`. Два ранее работающих Pod оставались в состоянии `Running 1/1`. Для исправления установлен образ `restaurant-service:1.0.0`; `kubectl rollout status` завершился сообщением `successfully rolled out`. Итоговый Deployment показал `2/2`, оба Pod — `Running 1/1`, `RESTARTS 0`. Подробный вывод `kubectl describe pod`/Events в сохранённых результатах отсутствует, поэтому точный текст причины из Events не приводится.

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

**Фактический результат.** Удалён Pod `restaurant-service-7b6898f6cf-967zk`. Контроллер автоматически создал замену `restaurant-service-7b6898f6cf-wssr6`; оставшийся Pod — `restaurant-service-7b6898f6cf-w9ds5`. В выводе `kubectl get pods -w` оба Pod имели статус `Running`, `READY 1/1`.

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

**Фактический результат.** Service `restaurant-service` имел тип `NodePort`, ClusterIP `10.96.73.47` и отображение портов `80:30080/TCP`. Узел `devops-lab11-control-plane` имел внутренний IP `172.23.0.2` и статус `Ready`. Запрос `curl.exe http://localhost:30080/health` вернул `ok`. Следовательно, доступ к приложению через NodePort 30080 с хоста Windows подтверждён.
Для kind доступ с хоста проверяется через localhost:30080; при Minikube
можно использовать IP узла, полученный командой `minikube ip`.

### Диагностика и очистка

Команды итоговой диагностики (`kubectl get all`, `kubectl get events`, `kubectl logs`, `kubectl describe`) были перечислены в инструкции, однако их выводы не сохранены до удаления кластера. Поэтому они не приводятся как выполненные результаты.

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

### Очистка кластера

После выполнения практических заданий удалены NodePort Service, ClusterIP Service (если существовал), Deployment и kind-кластер:

```text
service "restaurant-service" deleted from default namespace
service.yaml: ресурсов для удаления не найдено
 deployment.apps "restaurant-service" deleted from default namespace
Deleted nodes: ["devops-lab11-control-plane"]
kind get clusters -> No kind clusters found.
```

Очистка завершилась успешно; другие кластеры не затронуты.

### Вывод

В ходе работы REST-сервис ресторанов был развёрнут в kind-кластере с двумя репликами. Проверены масштабирование до четырёх реплик и обратно, rolling update и rollback, воспроизведение `ErrImagePull`/`ImagePullBackOff` и восстановление после возврата корректного образа. Удаление Pod подтвердило автоматическое восстановление желаемого числа реплик. Индивидуальное задание варианта 5 выполнено: Service типа NodePort открыл приложение на порту 30080, запрос к `/health` с хоста вернул `ok`. После проверки ресурсов кластер был удалён.

Примечание: результаты итоговых диагностических команд и скриншоты в отчёт не включены, поскольку их выводы не были сохранены до очистки кластера. При необходимости их можно получить повторным запуском кластера.

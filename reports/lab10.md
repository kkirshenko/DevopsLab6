# Отчёт по лабораторной работе №10
## Docker Compose — вариант 5

### Цель
Описать многоконтейнерное приложение декларативно, настроить PostgreSQL,
переменные окружения, healthcheck, named volume и reverse proxy.

### Адаптация варианта
Общие задания методички требуют заменить in-memory repository приложения
лабораторной №6 на PostgreSQL. Вариант 5 методички называет order-service,
однако в репозитории DevopsLab6 реализован REST/gRPC-сервис ресторанов.
Поэтому сохранена предметная область проекта, заменён только слой хранения,
а индивидуальная часть варианта — Nginx reverse proxy — применена к
существующему приложению.

### Архитектура
- app — существующий Go kit REST/gRPC-сервис;
- db — PostgreSQL 16;
- nginx — reverse proxy для HTTP API;
- backend — внутренняя bridge-сеть;
- pgdata — named volume базы данных.

PostgreSQL проверяется через pg_isready. Приложение запускается после
`service_healthy`. Nginx проксирует HTTP на `app:8080` и публикует порт
хоста APP_PORT (по умолчанию 8080). Пароли задаются в .env, который не
коммитится. gRPC слушает порт 9090 внутри сети приложения; наружу в рамках
этого Compose-стека опубликован только Nginx.

### Реализация
Добавлен `internal/restaurant/postgres.go`, реализующий существующий интерфейс
Repository методами Create, GetByID и ChangeRating. В `cmd/server/main.go`
при наличии DB_HOST выбирается PostgreSQL, без DB_HOST сохраняется
in-memory режим для прежних лабораторных и локальных тестов. Добавлен
HTTP endpoint `/health`, проверяющий соединение с БД.
Dockerfile собирает исходный проект из корня репозитория и запускает тот же
бинарник, что обслуживает HTTP и gRPC.

### Запуск

```powershell
cd labs/lab10
Copy-Item .env.example .env
# Установить сильный пароль в .env
docker compose config
docker compose up -d --build
docker compose ps
docker compose logs -f app
```

### Проверка REST API через Nginx

```powershell
$body = @{ id="r5"; name="Cafe"; address="Main 5"; rating=4.5; open=$true } | ConvertTo-Json -Compress
Invoke-RestMethod -Method Post -Uri http://localhost:8080/restaurants -ContentType "application/json" -Body $body
Invoke-RestMethod http://localhost:8080/restaurants/r5
$patch = @{ rating=4.9 } | ConvertTo-Json -Compress
Invoke-RestMethod -Method Patch -Uri http://localhost:8080/restaurants/r5 -ContentType "application/json" -Body $patch
Invoke-RestMethod http://localhost:8080/restaurants/r5
Invoke-RestMethod http://localhost:8080/health
```

Для gRPC внутри сети доступен адрес app:9090. Внешний доступ к HTTP API
идёт через Nginx.

### Персистентность
Создайте ресторан, выполните `docker compose down`, затем
`docker compose up -d` и прочитайте запись повторно. Она должна сохраниться
благодаря pgdata. Команда `docker compose down -v` удаляет том и данные.

### Логи, отладка и жизненный цикл
`docker compose logs -f app` показывает логи приложения.
`docker compose exec app sh` открывает shell контейнера.
`docker compose config` показывает итоговую конфигурацию.
`stop` останавливает контейнеры, `down` удаляет контейнеры и сеть, сохраняя
том, а `down -v` дополнительно удаляет данные.

### Healthcheck и reverse proxy
Healthcheck PostgreSQL использует pg_isready; Compose не запускает app до
готовности базы. Само приложение также повторяет подключение до 30 секунд
как дополнительную защиту. Healthcheck приложения проверяет /health, а
Nginx стартует после healthy app. Nginx слушает 80 внутри контейнера и
проксирует запросы на `http://app:8080`.

### Вывод
Реализован PostgreSQL repository в существующем Go kit сервисе и Compose-стек
с Nginx reverse proxy. Настроены постоянное хранение данных, параметры через
.env, healthcheck и внутренний DNS. Успешный запуск, сохранность данных и
статусы контейнеров необходимо подтвердить локальным выполнением команд
и скриншотами; удалённо Docker Engine в рамках подготовки файлов не запускался.

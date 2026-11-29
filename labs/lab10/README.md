# Лабораторная работа №10 — вариант 5

В Compose используется исходный сервис ресторанов из корня репозитория,
с сохранением HTTP и gRPC транспортов. In-memory repository заменён
PostgreSQL реализацией `internal/restaurant/postgres.go`; если переменная
DB_HOST не задана, приложение продолжает использовать память.

Nginx работает как HTTP reverse proxy: порт 80 контейнера направляет запросы
на `app:8080`. Порт хоста задаётся APP_PORT. PostgreSQL не опубликован
наружу, данные хранятся в named volume pgdata.

## Запуск (PowerShell)

```powershell
Copy-Item .env.example .env
# Замените пароль в .env на собственный
docker compose config
docker compose up -d --build
docker compose ps
docker compose logs -f app
```

Docker build context настроен на корень репозитория, поэтому Dockerfile
собирает `./cmd/server` и включает Go kit REST/gRPC реализацию.

## Проверка REST API через Nginx

```powershell
$body = @{ id="r5"; name="Cafe"; address="Main 5"; rating=4.5; open=$true } | ConvertTo-Json -Compress
Invoke-RestMethod -Method Post -Uri http://localhost:8080/restaurants -ContentType "application/json" -Body $body
Invoke-RestMethod http://localhost:8080/restaurants/r5
$patch = @{ rating=4.9 } | ConvertTo-Json -Compress
Invoke-RestMethod -Method Patch -Uri http://localhost:8080/restaurants/r5 -ContentType "application/json" -Body $patch
Invoke-RestMethod http://localhost:8080/restaurants/r5
Invoke-RestMethod http://localhost:8080/health
```

При смене APP_PORT в .env выполните `docker compose up -d`.
Проверить конфигурацию Nginx: `docker compose exec nginx nginx -t`.

## Персистентность и очистка

Создайте запись, выполните `docker compose down`, затем `docker compose up -d`
и убедитесь, что запись сохранилась. `docker compose down -v` удаляет pgdata
и все записи.

## Отладка

```powershell
docker compose logs -f app
docker compose exec app sh
docker compose config
docker compose stop
docker compose start
docker compose down
docker compose down -v
```

PostgreSQL healthcheck использует pg_isready. app зависит от
`condition: service_healthy`, Nginx — от healthy состояния app.

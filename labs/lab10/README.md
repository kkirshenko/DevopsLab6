# Лабораторная работа №10 — вариант 5

В основу взят REST-контракт сервиса ресторанов из лабораторной №6 (вариант 5):
`POST /restaurants`, `GET /restaurants/{id}`, `PATCH /restaurants/{id}`.
В методичке для варианта 5 указан order-service, но в данном репозитории
фактически реализован сервис ресторанов. Поэтому индивидуальное расширение
сохранено по смыслу: Nginx reverse proxy перед приложением, порт Nginx — 80
внутри контейнера, upstream — `app:8080`. Публичный порт задаётся APP_PORT.

## Состав стека

- app — Go REST API, PostgreSQL repository, health endpoint и request logging;
- db — PostgreSQL 16, healthcheck pg_isready, named volume pgdata;
- nginx — reverse proxy, единственный опубликованный сервис;
- сеть backend; app стартует только после healthy базы, nginx — после healthy app.

## Запуск (PowerShell)

```powershell
Copy-Item .env.example .env
# Замените пароль в .env
docker compose config
docker compose up -d --build
docker compose ps
docker compose logs -f app
```

## Проверка API через Nginx

```powershell
$body = @{ id="r5"; name="Cafe"; address="Main 5"; rating=4.5; open=$true } | ConvertTo-Json -Compress
Invoke-RestMethod -Method Post -Uri http://localhost:8080/restaurants -ContentType "application/json" -Body $body
Invoke-RestMethod http://localhost:8080/restaurants/r5
$patch = @{ rating=4.9 } | ConvertTo-Json -Compress
Invoke-RestMethod -Method Patch -Uri http://localhost:8080/restaurants/r5 -ContentType "application/json" -Body $patch
Invoke-RestMethod http://localhost:8080/restaurants/r5
Invoke-RestMethod http://localhost:8080/health
```

Если изменили APP_PORT в .env, выполните `docker compose up -d`; запросы
перейдут на новый порт хоста. PostgreSQL не публикуется наружу.

## Персистентность

Создайте ресторан, затем:

```powershell
docker compose down
docker compose up -d
Invoke-RestMethod http://localhost:8080/restaurants/r5
```

Запись должна сохраниться благодаря pgdata. Команда `docker compose down -v`
удаляет named volume, после чего база создаётся заново и запись исчезает.

## Логи, отладка и жизненный цикл

```powershell
docker compose logs -f app
docker compose exec app sh
docker compose config
docker compose stop
docker compose start
docker compose down
docker compose down -v
```

`stop` останавливает контейнеры, но оставляет их и сеть; `down` удаляет
контейнеры и сеть, сохраняя named volume; `down -v` дополнительно удаляет данные.

## Проверка зависимости от healthcheck

Остановите стек, временно уберите healthcheck db или условие
`condition: service_healthy`, пересоберите и запустите. В этой реализации
приложение дополнительно повторяет подключение к БД до 30 секунд, поэтому
вместо немедленного падения оно может дождаться БД; это осознанная защита
от гонки запуска. Для демонстрации зависимости Compose верните конфигурацию
healthcheck и проверьте `docker compose ps`: db должен быть healthy до старта app.
Не утверждайте, что ошибка подключения гарантированно возникнет при обычном
старте — результат зависит от времени готовности БД.

## Reverse proxy

Nginx слушает 80 внутри контейнера и проксирует все пути на `http://app:8080`.
Проверить конфигурацию: `docker compose exec nginx nginx -t`.
Внешний доступ к приложению идёт только через Nginx.

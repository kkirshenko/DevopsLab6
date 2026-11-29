# Отчёт по лабораторной работе №10
## Docker Compose — вариант 5

### Цель
Описать многоконтейнерное приложение декларативно, настроить PostgreSQL,
переменные окружения, healthcheck, named volume и reverse proxy.

### Адаптация варианта
Общие задания методички требуют заменить in-memory repository приложения
лабораторной №6 на PostgreSQL. Вариант 5 методички указывает order-service,
однако в репозитории DevopsLab6 фактически реализован REST/gRPC-сервис
ресторанов. Поэтому сохранён API существующего проекта (создание ресторана,
получение по ID, изменение рейтинга), а индивидуальная часть варианта —
Nginx reverse proxy — применена к нему без подмены предметной области.

### Архитектура
- app — Go REST API и PostgreSQL repository;
- db — PostgreSQL 16;
- nginx — reverse proxy, внешний вход в приложение;
- backend — внутренняя bridge-сеть;
- pgdata — named volume базы данных.

PostgreSQL проверяется через pg_isready. Приложение зависит от
`service_healthy`. Nginx проксирует на `app:8080` и публикует порт хоста
APP_PORT (по умолчанию 8080). Пароли задаются в .env, который не коммитится.

### Реализация
Файлы: `labs/lab10/main.go`, `Dockerfile`, `compose.yaml`,
`nginx/default.conf`, `.env.example`. Репозиторий использует PostgreSQL
через pgx stdlib. Таблица restaurants создаётся при старте, операции
выполняются параметризованными SQL-запросами.

### Проверка

```powershell
cd labs/lab10
Copy-Item .env.example .env
# Установить сильный пароль в .env
docker compose config
docker compose up -d --build
docker compose ps
docker compose logs -f app
```

Через Nginx проверьте POST /restaurants, GET /restaurants/{id},
PATCH /restaurants/{id}, затем повторный GET. Примеры запросов находятся
в `labs/lab10/README.md`.

Для проверки персистентности создайте запись, выполните
`docker compose down`, затем `docker compose up -d` и прочитайте запись.
Она должна сохраниться. После `docker compose down -v` данные удаляются.

### Управление стеком
`docker compose logs -f app` показывает журналы запросов.
`docker compose exec app sh` открывает shell контейнера приложения.
`docker compose config` показывает итоговую конфигурацию после подстановки.
`stop` сохраняет контейнеры, `down` удаляет контейнеры и сеть, `down -v`
также удаляет named volume.

### Проверка зависимости от healthcheck
Приложение дополнительно повторяет подключение к БД до 30 секунд, поэтому
может пережить временно недоступную БД при старте. Это осознанная защита
от гонки запуска; Compose всё равно ждёт healthy перед запуском app.
Не следует утверждать, что ошибка подключения гарантированно возникнет
при обычном старте. Удалите healthcheck/условие только для контролируемого
эксперимента, затем верните конфигурацию.

### Reverse proxy
Nginx слушает 80 внутри контейнера и проксирует все пути на `http://app:8080`.
Проверить конфигурацию: `docker compose exec nginx nginx -t`.
Внешний доступ к приложению идёт только через Nginx.

### Вывод
Подготовлен Compose-стек с PostgreSQL и Nginx reverse proxy. Настроены
постоянное хранение данных, параметры через .env, healthcheck и внутренний
DNS. Фактическое успешное выполнение команд, сохранность данных и статусы
health следует подтвердить выводом локального Docker и скриншотами.

# Лабораторная работа № 9 — вариант 5

## Тема

Сборка и запуск Go HTTP-сервиса в Docker. Сравнение обычного и минимального production-образов, настройка проверки работоспособности контейнера и тегирование образов.

## Цель работы

Получить практические навыки:
- сборки Docker-образа Go-приложения;
- сравнения обычной и многоэтапной сборки;
- запуска приложения в минимальном образе без root-привилегий;
- настройки Docker HEALTHCHECK;
- присвоения нескольких тегов одному образу и публикации образа в Docker Hub.

## Реализация

В каталоге `labs/lab9` размещены:
- `main.go` — HTTP-сервис цитат;
- `Dockerfile.naive` — вариант сборки для сравнения;
- `Dockerfile` — многоэтапная сборка с distroless runtime;
- `.dockerignore` — исключения из контекста сборки;
- `go.mod` — описание Go-модуля.

Сервис предоставляет следующие endpoints:

| Метод и путь | Назначение |
|---|---|
| `GET /quote` | Возвращает случайную цитату |
| `GET /quotes` | Возвращает список цитат |
| `GET /health` | Проверяет работоспособность сервиса |

## Сборка и запуск

Команды ниже выполняются из каталога `labs/lab9`:

```powershell
docker build -f Dockerfile.naive -t quotes:naive .
docker image ls quotes:naive

docker build -t quotes:1.0.0 .
docker image ls quotes:1.0.0

docker run -d --name quotes -p 8080:8080 quotes:1.0.0
Invoke-RestMethod http://localhost:8080/quote
Invoke-RestMethod http://localhost:8080/quotes
Invoke-RestMethod http://localhost:8080/health

docker ps
docker inspect --format='{{json .State.Health}}' quotes
```

Фактические результаты выполнения команд, размеры образов и снимки экрана необходимо внести после запуска на локальной машине. Они не подменяются предполагаемыми значениями.

## Многоэтапная сборка и минимальный runtime

Production Dockerfile собирает приложение на этапе Go builder, а затем переносит исполняемый файл в образ `gcr.io/distroless/static`. Для сборки используется `CGO_ENABLED=0`, поэтому бинарный файл не требует динамических системных библиотек.

Образ запускается от непривилегированного пользователя `nonroot`. В runtime-образе отсутствуют shell и пакетный менеджер, что уменьшает поверхность атаки и размер итогового образа.

Проверка здоровья реализована запуском того же бинарного файла с аргументом `healthcheck`. Поэтому для HEALTHCHECK не требуются `curl`, `wget` или shell внутри контейнера.

## Тегирование образа

После успешной сборки production-образа выполняются команды:

```powershell
docker tag quotes:1.0.0 quotes:1.0
docker tag quotes:1.0.0 quotes:1
docker tag quotes:1.0.0 quotes:latest
docker tag quotes:1.0.0 quotes:stable
docker image ls quotes
```

Все перечисленные теги должны ссылаться на один и тот же IMAGE ID.

## Публикация в Docker Hub

После входа в Docker Hub и замены `DOCKERHUB_USERNAME` на собственный идентификатор:

```powershell
docker login
docker tag quotes:1.0.0 DOCKERHUB_USERNAME/quotes:1.0.0
docker tag quotes:1.0.0 DOCKERHUB_USERNAME/quotes:latest
docker push DOCKERHUB_USERNAME/quotes:1.0.0
docker push DOCKERHUB_USERNAME/quotes:latest
docker rmi DOCKERHUB_USERNAME/quotes:1.0.0
docker pull DOCKERHUB_USERNAME/quotes:1.0.0
docker run --rm -p 8080:8080 DOCKERHUB_USERNAME/quotes:1.0.0
```

Публикация выполняется только после проверки локальной сборки. Токены и пароли Docker Hub нельзя сохранять в репозитории.

## Сравнение образов и проверка HEALTHCHECK

Размеры образов можно получить командами:

```powershell
docker image inspect quotes:naive --format='{{.Size}}'
docker image inspect quotes:1.0.0 --format='{{.Size}}'
```

Время повторной сборки можно измерить командой:

```powershell
Measure-Command { docker build -t quotes:repeat . }
```

Для отрицательной проверки HEALTHCHECK следует временно изменить обработчик `/health`, чтобы он возвращал HTTP 500, пересобрать образ и проверить переход контейнера в состояние `unhealthy`. После проверки необходимо вернуть HTTP 200 и пересобрать рабочий образ.

Фактические размеры, время сборки и результаты отрицательного сценария заполняются по результатам эксперимента на машине исполнителя.

## Вывод

В лабораторной работе подготовлен Go HTTP-сервис и Docker-конфигурации для сравнения обычной и многоэтапной сборки. Production-вариант использует статический бинарный файл, минимальный distroless runtime, непривилегированного пользователя и HEALTHCHECK без внешних утилит. Команды для проверки endpoints, тегирования, публикации и сравнения образов приведены выше.

Перед сдачей необходимо выполнить команды на локальной машине и добавить фактические результаты и снимки экрана.

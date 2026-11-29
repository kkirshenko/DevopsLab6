# Лабораторная работа №9 — вариант 5: сервис цитат

Go HTTP-сервис с фиксированным списком цитат:
- `GET /quote` — случайная цитата;
- `GET /quotes` — полный список;
- `GET /health` — проверка работоспособности.

## Сборка и запуск

```powershell
docker build -f Dockerfile.naive -t quotes:naive .
docker image ls quotes:naive
docker build -t quotes:1.0.0 .
docker image ls quotes:1.0.0
docker run -d --name quotes -p 8080:8080 quotes:1.0.0
Invoke-RestMethod http://localhost:8080/quote
Invoke-RestMethod http://localhost:8080/quotes
docker ps
docker inspect --format='{{json .State.Health}}' quotes
```

## Тегирование

```powershell
docker tag quotes:1.0.0 quotes:1.0
docker tag quotes:1.0.0 quotes:1
docker tag quotes:1.0.0 quotes:latest
docker tag quotes:1.0.0 quotes:stable
docker image ls quotes
```

Все теги локального образа должны показывать один IMAGE ID.

## Публикация (после входа в Docker Hub)

Замените DOCKERHUB_USERNAME своим Docker Hub ID:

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

## Почему distroless/static

Бинарник собран с `CGO_ENABLED=0` и не требует динамических системных библиотек.
Образ `distroless/static` содержит только минимальный runtime для статических
программ, не содержит shell и пакетного менеджера. Вариант `static` подходит
лучше `base`, поскольку приложению не нужны glibc и другие динамические
библиотеки. В отличие от `scratch`, distroless предоставляет минимальный
набор системных данных и сертификатов. Запуск от non-root задан явно.

Healthcheck реализован вызовом того же бинарника с аргументом `healthcheck`;
поэтому ему не нужны curl, wget или shell внутри distroless-контейнера.

## Сравнение образов и HEALTHCHECK

Размеры и время сборки/старта зависят от Docker, BuildKit, платформы и кэша.
Зафиксируйте фактические значения командами:

```powershell
docker image inspect quotes:naive --format='{{.Size}}'
docker image inspect quotes:1.0.0 --format='{{.Size}}'
Measure-Command { docker build -t quotes:repeat . }
docker ps --filter name=quotes
```

Для проверки отрицательного сценария временно измените обработчик `/health`
на HTTP 500, пересоберите образ и убедитесь, что статус станет `unhealthy`.
Затем верните HTTP 200 и пересоберите образ. Не оставляйте сломанную проверку
в итоговой версии.

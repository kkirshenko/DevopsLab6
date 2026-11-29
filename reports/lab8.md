# Отчёт по лабораторной работе №8
## Основы Docker — вариант 5

### Цель
Освоить запуск контейнеров, сети, тома и публикацию портов.

### Индивидуальное задание
По варианту 5 развёрнуты MongoDB и Mongo Express в одной пользовательской
сети. Mongo Express доступен на http://localhost:8082 и обращается к MongoDB
по DNS-имени контейнера `mongo`.

### Реализация
Файлы находятся в `labs/lab8/`:
- `docker-compose.yml` — сервисы mongo и mongo-express, сеть dbnet, том mongo_data;
- `mongo-init.js` — создание коллекции students и трёх документов;
- `.env.example` — шаблон параметров авторизации.

MongoDB имеет healthcheck через mongosh ping. Mongo Express запускается
после успешной проверки базы. Данные хранятся в named volume.

### Команды проверки

```powershell
cd labs/lab8
Copy-Item .env.example .env
# Установить собственные пароли в .env
docker compose up -d
docker compose ps
docker network inspect lab8_dbnet
docker exec lab8-mongo mongosh -u admin -p <пароль> --authenticationDatabase admin lab8 --eval "db.students.countDocuments()"
docker compose down
docker compose up -d
```

Ожидаемое число документов — 3, в том числе после пересоздания контейнеров.
Это подтверждает сохранность данных в mongo_data. Для полного удаления
данных используется `docker compose down -v`.

### Вывод
Создан многоконтейнерный стек MongoDB + Mongo Express, настроены общая сеть,
DNS-обращение по имени сервиса, healthcheck, публикация порта и постоянное
хранение данных. Фактический результат запуска подтверждается выводом
команд и скриншотами, которые необходимо приложить после локальной проверки.

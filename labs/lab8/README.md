# Лабораторная работа №8 — вариант 5

Стек MongoDB + Mongo Express в общей пользовательской сети `dbnet`.
Mongo Express опубликован на http://localhost:8082 и подключается к MongoDB
по DNS-имени сервиса `mongo`. Named volume `mongo_data` сохраняет данные.

## Запуск (PowerShell)

```powershell
Copy-Item .env.example .env
# Измените пароли в .env
docker compose up -d
docker compose ps
docker compose logs -f mongo-express
```

Откройте http://localhost:8082 и войдите с учётными данными ME_USER/ME_PASSWORD.
Инициализационный скрипт создаёт БД lab8, коллекцию students и три документа.

## Проверки

```powershell
docker network inspect lab8_dbnet
docker exec lab8-mongo mongosh -u admin -p <пароль> --authenticationDatabase admin lab8 --eval "db.students.find().toArray()"
docker compose down
docker compose up -d
docker exec lab8-mongo mongosh -u admin -p <пароль> --authenticationDatabase admin lab8 --eval "db.students.countDocuments()"
```

Последняя команда должна вернуть 3: named volume переживает пересоздание контейнеров.
Для полного сброса данных используйте `docker compose down -v`.

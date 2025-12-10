Website Availability Checker

### Запуск проекта

1. Склонируйте репозиторий
```bash
  git clone https://github.com/krllvv/website-availability-checker
  cd website-availability-checker
```
2. Запустите локально
```bash
  go run ./cmd/app 
```

Переменные окружения:
- `SERVER_PORT` - порт сервера HTTP, по умолчанию `8080`
- `FILE_PATH` - путь до файла для сохранения данных, по умолчанию `data/data.json`

Архитектура и паттерны:

- Graceful shutdown - остановка сервера с ожиданием завершения активных запросов
- Dependency injection - `App` собирается с помощью `Repository`, `Service`, `Handler` и прокидывает зависимости
- Worker pool - фиксированный пул воркеров обрабатывает задачи `pending` при восстановлении после запуска
- Репозиторий записывает данные в JSON атомарно, при старте читает его и восстанавливает состояние

Примеры запросов:

#### POST /checkLink
```bash
curl -L 'localhost:8080/checkLinks' \
-H 'Content-Type: application/json' \
-d '{
    "links": [
        "gg.c",
        "yandex.ru"
    ]
}'
```

#### POST /createReport
```bash
curl -L 'localhost:8080/createReport' \
-H 'Content-Type: application/json' \
-d '{
    "links_list": [1]
}'
```


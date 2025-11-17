# QNA Service - Сервис вопросов и ответов

Простой API для создания вопросов и ответов. Запускается одной командой!

## Быстрый старт

```bash
 docker-compose up
```

После запуска API доступно на http://localhost:8080

## API Endpoints
Вопросы:

GET /questions - список всех вопросов

POST /questions - создать вопрос

GET /questions/{id} - получить вопрос с ответами

DELETE /questions/{id} - удалить вопрос (с ответами)

Ответы:

POST /questions/{id}/answers - добавить ответ

GET /answers/{id} - получить ответ

DELETE /answers/{id} - удалить ответ

## Примеры использования

```bash
# Создать вопрос
curl -X POST http://localhost:8080/questions \
  -H "Content-Type: application/json" \
  -d '{"text": "Как работает Docker?"}'

# Получить все вопросы
curl http://localhost:8080/questions

# Добавить ответ
curl -X POST http://localhost:8080/questions/1/answers
```

## Управление
 
```bash
# Остановка
docker-compose down

# Просмотр логов
docker-compose logs app

# Полная пересборка
docker-compose down && docker-compose up --build
```

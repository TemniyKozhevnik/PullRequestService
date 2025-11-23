# PullRequestService

PullRequestService — это сервис на Go для управления pull request'ами и назначением ревьюверов внутри команд. Сервис использует PostgreSQL в качестве базы данных и поддерживает Docker для локального запуска и разработки.

---

## Функциональность

- Создание и управление командами с участниками
- Создание pull request'ов и назначение ревьюверов
- Переназначение ревьювера на другого активного участника команды
- Управление статусами pull request'ов (OPEN, MERGED и др.)
- Простая интеграция с PostgreSQL через pgx

---

## Технологии

- Go 1.25
- PostgreSQL 15
- Docker & Docker Compose
- pgx (PostgreSQL драйвер для Go)
- migrate (для миграций базы данных)

---

## Установка и запуск

### 1. Клонирование репозитория
```bash
git clone https://github.com/TemniyKozhevnik/PullRequestService.git
cd PullRequestService
```

### 2. Настройка окружения
Скопируйте .env.example в .env(в корне проекта, где docker-compose.yaml) и задайте свои параметры:

```bash
POSTGRES_HOST=db
POSTGRES_PORT=5433
POSTGRES_USERNAME=user
POSTGRES_PASSWORD=pass
POSTGRES_DATABASE=pr
APP_PORT=8080
```

### 3. Запуск через Docker Compose
Выполните

```bash
sudo docker compose up --build
```
Скрипт автоматически дождется запуска базы данных и выполнит миграции.

### 4. Доступ к API
Сервис будет доступен на http://localhost:8080.
Документаций API находится в файле openapi.yaml

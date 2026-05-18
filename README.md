# ♟️ Шахматы онлайн (Go + WebSocket)

Онлайн шахматы для двух игроков. Backend на Go, фронтенд — чистый HTML/JS.

## Возможности
- Игра двух игроков в реальном времени через WebSocket
- Валидация всех шахматных ходов
- Автоматический переворот доски для чёрных
- Комнаты — можно иметь несколько игр одновременно
- Повышение пешки до ферзя
- Адаптивный дизайн (мобильный / десктоп)

## Запуск локально

```bash
# Установить зависимости
go mod tidy

# Запустить сервер
go run main.go

# Открыть в браузере
open http://localhost:8080
```

## Деплой через Docker

```bash
# Сборка и запуск
docker-compose up -d

# Проверить логи
docker-compose logs -f
```

## Деплой на VPS (Ubuntu/Debian)

### 1. Установить Docker
```bash
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
```

### 2. Скопировать файлы на сервер
```bash
scp -r chess/ user@your-server:/opt/chess
```

### 3. Запустить
```bash
cd /opt/chess
docker-compose up -d
```

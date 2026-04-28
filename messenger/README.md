# Telegram Clone - Мессенджер на React и Golang

Простой клон Telegram с возможностью обмена сообщениями в реальном времени.

## Структура проекта

```
messenger/
├── backend/          # Golang сервер
│   └── main.go
└── frontend/         # React приложение
    ├── public/
    │   └── index.html
    └── src/
        └── index.js
```

## Запуск

### Backend (Golang)

```bash
cd messenger/backend
go mod tidy
go run main.go
```

Сервер запустится на порту 8080.

### Frontend (React)

```bash
cd messenger/frontend
npm install
npm run build
```

Или для разработки:

```bash
npm run dev
```

Приложение будет доступно на http://localhost:3000

## Функционал

- ✅ Список чатов
- ✅ Отправка сообщений
- ✅ Получение сообщений в реальном времени (WebSocket)
- ✅ Отображение времени сообщений
- ✅ Автоматическая прокрутка к новым сообщениям

## Технологии

**Backend:**
- Go 1.x
- Gorilla Mux (роутинг)
- Gorilla WebSocket (real-time сообщения)

**Frontend:**
- React 18
- WebSocket API
- Webpack

## API Endpoints

- `GET /api/chats` - получить список чатов
- `POST /api/chats` - создать новый чат
- `GET /api/chats/{chat_id}/messages` - получить сообщения чата
- `GET /api/users` - получить список пользователей
- `WS /ws?user_id={id}` - WebSocket подключение для real-time сообщений

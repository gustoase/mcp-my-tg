# mcp-my-tg

MCP-сервер для личного Telegram. Подключается к твоему аккаунту через MTProto и дает AI-ассистентам (Claude Code, Cursor) доступ к чатам, сообщениям и медиа.

## Что умеет

12 MCP-тулов:

| Тул | Описание |
|-----|----------|
| `tg_folders_list` | Список папок Telegram |
| `tg_chats_list` | Список чатов (с фильтром по папке/поиску) |
| `tg_chat_info` | Инфо о чате: участники, описание, пин |
| `tg_messages_read` | Чтение сообщений (авто-транскрипция голосовых) |
| `tg_messages_search` | Поиск сообщений по тексту и типу медиа |
| `tg_message_send` | Отправка сообщений (режим readwrite) |
| `tg_media_get` | Скачивание медиа (фото/видео/документы) |
| `tg_voice_transcribe` | Транскрипция голосовых через Whisper API |
| `tg_file_download` | Скачивание файлов-вложений |
| `tg_config_get` | Текущая конфигурация |
| `tg_unread_summary` | Сводка непрочитанных сообщений |

## Быстрый старт

### 1. Сборка

```bash
git clone https://github.com/a-drozdov/mcp-my-tg.git
cd mcp-my-tg
go build -o mcp-my-tg ./cmd/mcp-my-tg/
```

Бинарник `mcp-my-tg` появится в текущей папке.

Чтобы вызывать из любого места:

```bash
# Вариант 1: скопировать в PATH
sudo cp mcp-my-tg /usr/local/bin/

# Вариант 2: симлинк
ln -sf "$(pwd)/mcp-my-tg" /usr/local/bin/mcp-my-tg
```

### 2. Настройка через Web UI

```bash
mcp-my-tg web
```

Откроется браузер на `http://localhost:9876`. Пройди визард:

1. **API Credentials** -- получи API ID и API Hash на [my.telegram.org](https://my.telegram.org) -> API development tools -> Create application
2. **Phone Verification** -- введи номер телефона, потом код из Telegram/SMS. Если есть 2FA -- введи пароль
3. **Transcription** (опционально) -- настрой Whisper API для транскрипции голосовых (OpenAI, Groq, или свой)
4. **Access Mode** -- `readonly` (AI только читает) или `readwrite` (AI может отправлять сообщения от твоего имени)

После визарда на странице **Folders & Chats** выбери, к каким папкам и чатам AI будет иметь доступ.

### 3. Подключение к Claude Code

Добавь в `~/.claude/settings.json`:

```json
{
  "mcpServers": {
    "my-telegram": {
      "command": "mcp-my-tg",
      "args": ["serve"]
    }
  }
}
```

Если бинарник не в PATH, укажи полный путь:

```json
{
  "mcpServers": {
    "my-telegram": {
      "command": "/полный/путь/до/mcp-my-tg",
      "args": ["serve"]
    }
  }
}
```

### 4. Подключение к Cursor

Добавь в `.cursor/mcp.json` в корне проекта (или глобально):

```json
{
  "mcpServers": {
    "my-telegram": {
      "command": "mcp-my-tg",
      "args": ["serve"]
    }
  }
}
```

### 5. Проверка

```bash
# Статус: конфиг, авторизация, настройки
mcp-my-tg status
```

После подключения MCP-сервера в Claude Code можно спросить:
- "Покажи непрочитанные сообщения"
- "Найди в чате X сообщения про Y"
- "Что нового в папке Работа?"

## Команды

| Команда | Описание |
|---------|----------|
| `mcp-my-tg serve` | Запуск MCP-сервера (stdio, для Claude/Cursor) |
| `mcp-my-tg web` | Web UI для настройки и авторизации |
| `mcp-my-tg web --port 8080` | Web UI на кастомном порту |
| `mcp-my-tg web --no-browser` | Без автооткрытия браузера |
| `mcp-my-tg status` | Проверка статуса |

## Конфигурация

Файл: `~/.mcp-tg/config.yaml` (создается автоматически)

```yaml
telegram:
  api_id: 12345678
  api_hash: abcdef1234567890

access:
  folders: ["Работа", "Личное"]   # Пустой список = всё разрешено
  chats: ["123456789"]             # ID чатов
  mode: readonly                   # readonly | readwrite

media:
  cache_dir: ~/.mcp-tg/media
  cache_max_size: 1GB
  auto_transcribe_voice: false
  max_file_download_size: 50MB
  transcription:
    enabled: false
    base_url: https://api.openai.com/v1
    api_key: sk-...
    model: whisper-1

web:
  port: 9876
```

Конфиг подхватывает изменения на лету (hot-reload).

## Транскрипция голосовых

Поддерживаются любые OpenAI-совместимые Whisper API:

| Провайдер | Base URL | Модель |
|-----------|----------|--------|
| OpenAI | `https://api.openai.com/v1` | `whisper-1` |
| Groq | `https://api.groq.com/openai/v1` | `whisper-large-v3-turbo` |
| polza.ai | `https://api.polza.ai/api/v1` | `whisper-1` |
| Свой | любой совместимый URL | любая модель |

## Безопасность

- Сессия Telegram хранится локально в `~/.mcp-tg/session.json`
- MCP-сервер работает только через stdio (не слушает сеть)
- Web UI слушает только `127.0.0.1` (локальный доступ)
- Режим `readonly` по умолчанию -- AI не может отправлять сообщения
- Доступ ограничивается по папкам и конкретным чатам

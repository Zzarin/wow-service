# Word of Wisdom Service

Монорепозиторий, содержащий TCP сервер и клиент для системы "Word of Wisdom" с защитой от DDOS атак через Proof of Work (POW) механизм.

## Компоненты

- **Server** - TCP сервер, который генерирует POW challenge и отправляет случайные цитаты после успешной верификации
- **Client** - TCP клиент, который решает POW challenge и получает цитаты от сервера

## Запуск

### Использование Makefile

```bash
# Запустить сервер (логи отображаются сразу)
make server_start

# Остановить сервер (Ctrl+C или в другом терминале)
make server_stop

# Перезапустить сервер
make server_restart

# Запустить клиент
make client_start

# Собрать образы сервера и клиента
make build

# Собрать только образ сервера
make build_server

# Собрать только образ клиента
make build_client

# Запустить тесты
make test

# Показать все доступные команды
make help
```

**Примечание:** 
- Настройки задаются через переменные окружения системы (см. раздел "Конфигурация")
- Если переменные окружения не заданы, используются значения по умолчанию
- Makefile автоматически создает Docker сеть `wow-network`
- Сервер запускается в foreground режиме, логи отображаются сразу
- Для остановки используйте Ctrl+C или выполните `make server_stop` в другом терминале

## Конфигурация

Все параметры настраиваются через переменные окружения системы. Если переменная не задана, используется значение по умолчанию:

### Переменные окружения сервера

| Переменная | Описание | Значение по умолчанию |
|------------|-----------|----------------------|
| `WOW_SERVER_PORT` | Порт сервера | `:8080` |
| `WOW_SERVER_DIFFICULTY` | Сложность POW (количество ведущих нулей) | `4` |
| `WOW_SERVER_CHALLENGE_TIMEOUT` | Таймаут для получения решения | `2m` |
| `WOW_SERVER_MAX_CONNECTIONS` | Максимальное количество одновременных соединений | `1000` |
| `WOW_SERVER_RATE_LIMIT_REQUESTS` | Количество разрешенных запросов с одного IP | `5` |
| `WOW_SERVER_RATE_LIMIT_WINDOW` | Окно времени для rate limiting | `1m` |
| `WOW_SERVER_CHALLENGE_TTL` | Время жизни challenge | `5m` |
| `WOW_SERVER_QUOTES_FILE` | Путь к файлу с цитатами | `quotes/wisdom.txt` |

### Переменные окружения клиента

| Переменная | Описание | Значение по умолчанию |
|------------|-----------|----------------------|
| `WOW_CLIENT_HOST` | Хост сервера | `localhost` |
| `WOW_CLIENT_HOST_PORT` | Порт сервера | `8080` |
| `WOW_CLIENT_TIMEOUT` | Таймаут соединения | `5m` |

**Примечание:** Для временных значений (timeout, window, TTL) используйте формат Go duration: `1m`, `30s`, `2h`, и т.д.

### Пример использования переменных окружения

```bash
# Запуск сервера с кастомными настройками
export WOW_SERVER_PORT=:8089
export WOW_SERVER_DIFFICULTY=4
export WOW_SERVER_CHALLENGE_TIMEOUT=2m
make server_start

# Запуск клиента с кастомными настройками
# ВАЖНО: В Docker сети используйте имя контейнера сервера (например, wow-server)
# НЕ используйте localhost или 0.0.0.0!
export WOW_CLIENT_HOST=wow-server
export WOW_CLIENT_HOST_PORT=8089
export WOW_CLIENT_TIMEOUT=5m
make client_start

# Или задать переменные прямо в команде
WOW_SERVER_PORT=:8089 WOW_SERVER_DIFFICULTY=4 make server_start
```

Если переменные окружения не заданы, используются значения по умолчанию из конфигурации.

## Структура проекта

```
wow-service/
├── cmd/
│   ├── server/
│   │   └── main.go                 # Точка входа сервера
│   └── client/
│       └── main.go                 # Точка входа клиента
├── internal/
│   ├── config/
│   │   └── config.go               # Единая конфигурация (Client и Server)
│   ├── domain/                     # Domain layer (entities)
│   │   ├── challenge.go            # Challenge entity
│   │   ├── quote.go                # Quote entity
│   │   └── pow.go                  # POW domain logic
│   ├── application/                # Application layer (services)
│   │   ├── challenge_service.go    # Challenge generation service
│   │   ├── pow_service.go          # POW verification service
│   │   ├── quote_service.go        # Quote selection service
│   │   └── pow_solver.go           # POW solver service (client)
│   ├── infrastructure/             # Infrastructure layer
│   │   ├── tcp/
│   │   │   ├── server.go           # TCP server implementation
│   │   │   └── client.go           # TCP client implementation
│   │   ├── storage/
│   │   │   ├── quotes.go          # In-memory quotes storage
│   │   │   └── challenge_store.go # Challenge storage with expiration
│   │   ├── pow/
│   │   │   ├── hashcash.go         # Hashcash POW implementation
│   │   │   └── hashcash_test.go    # Тесты POW логики
│   │   └── limiter/
│   │       └── ip_rate_limiter.go  # IP-based rate limiter
│   └── presentation/               # Presentation layer
│       ├── protocol.go             # Protocol message encoding/decoding
│       └── protocol_test.go         # Тесты протокола
├── pkg/
│   └── protocol/
│       └── messages.go             # Protocol message types
├── quotes/
│   └── wisdom.txt                  # Коллекция цитат
├── .ci/
│   ├── Dockerfile.server           # Dockerfile для сервера
│   └── Dockerfile.client           # Dockerfile для клиента
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

## Протокол

### Формат сообщений (бинарный протокол)

#### Challenge Request (Server → Client)
```
[Type: 1 byte] [Challenge: 32 bytes] [Difficulty: 1 byte] [Timestamp: 8 bytes] [Nonce: 8 bytes]
```
- Type: `0x01` (MsgTypeChallenge)
- Challenge: 32 случайных байта
- Difficulty: количество ведущих нулей (1-255)
- Timestamp: Unix timestamp (8 bytes, big endian)
- Nonce: зарезервировано, всегда 0 в challenge

#### Challenge Response (Client → Server)
```
[Type: 1 byte] [Challenge: 32 bytes] [Nonce: 8 bytes] [Hash: 32 bytes]
```
- Type: `0x02` (MsgTypeSolution)
- Challenge: тот же challenge, что был отправлен сервером
- Nonce: найденное значение nonce
- Hash: SHA-256(challenge + nonce + timestamp)

#### Quote Response (Server → Client)
```
[Type: 1 byte] [Length: 4 bytes] [Quote: N bytes]
```
- Type: `0x03` (MsgTypeQuote)
- Length: длина цитаты в байтах (4 bytes, big endian)
- Quote: текст цитаты (UTF-8)

## Как это работает

1. Клиент подключается к серверу по TCP
2. Сервер отправляет challenge (случайные 32 байта, difficulty, timestamp)
3. Клиент решает POW challenge, перебирая nonce до тех пор, пока SHA-256(challenge + nonce + timestamp) не будет начинаться с N нулей (где N = difficulty)
4. Клиент отправляет решение (challenge, nonce, hash) серверу
5. Сервер верифицирует решение и отправляет случайную цитату
6. Клиент выводит полученную цитату

## Почему выбран такой протокол

### Challenge-Response протокол

**Challenge-Response протокол** выбран по следующим причинам:

- **Безопасность**: Сервер генерирует уникальный challenge для каждого соединения, предотвращая replay атаки
- **Эффективность**: Клиент выполняет вычислительную работу, снижая нагрузку на сервер
- **Масштабируемость**: Сервер не тратит ресурсы на генерацию сложных задач, только на верификацию
- **Гибкость**: Сложность можно динамически настраивать в зависимости от нагрузки
- **Стандартность**: Подход используется в множестве криптографических протоколов (TLS handshake, OAuth, и др.)

### Бинарный протокол

**Бинарный протокол** вместо текстового выбран по следующим причинам:

- **Производительность**: Меньше overhead на парсинг
- **Компактность**: Меньший размер сообщений
- **Надежность**: Четкая структура данных, меньше ошибок парсинга

## POW алгоритм

### Hashcash-подобный алгоритм (SHA-256)

**Hashcash-подобный алгоритм** выбран по следующим причинам:

- Стандартный подход, используемый в Bitcoin и других криптопротоколах
- Простая реализация без внешних зависимостей
- Эффективная защита от DDOS (вычислительная сложность)
- Легко настраивать сложность (количество ведущих нулей)
- Хорошо изучен и протестирован в продакшн средах

### Алгоритм работы:

1. **Генерация challenge**: Сервер генерирует 32 случайных байта
2. **Отправка challenge**: Сервер отправляет challenge, difficulty и timestamp клиенту
3. **Решение POW**: Клиент перебирает nonce и вычисляет SHA-256(challenge + nonce + timestamp) до тех пор, пока hash не будет начинаться с N нулей (где N = difficulty)
4. **Верификация**: Сервер проверяет решение и отправляет цитату при успехе

## Защита от DDOS атак

### Многоуровневая защита

**Проблема**: Злоумышленник может массово запрашивать challenge без решения POW, перегружая сервер.

**Решение - комбинация мер:**

1. **Rate Limiting по IP**
   - Ограничение количества новых соединений с одного IP за единицу времени
   - По умолчанию: максимум 5 соединений в минуту с одного IP
   - Реализация: in-memory map с IP -> timestamp[] и автоматическая очистка старых записей

2. **Connection Timeout**
   - Автоматическое закрытие соединений, которые не отправили решение в течение заданного времени (по умолчанию 2 минуты)
   - Предотвращает накопление "висячих" соединений

3. **Challenge Expiration**
   - Каждый challenge имеет timestamp и срок жизни (по умолчанию 5 минут)
   - Сервер не принимает решения для истекших challenge
   - Предотвращает replay атаки и использование старых challenge

4. **Max Connections Limit**
   - Ограничение общего количества одновременных соединений (по умолчанию 1000)
   - При достижении лимита новые соединения отклоняются
   - Защита от исчерпания ресурсов сервера

5. **One-time Challenge Usage**
   - Каждый challenge может быть использован только один раз
   - После успешной верификации challenge удаляется из хранилища
   - Предотвращает повторное использование решений

## Архитектура

Проект следует принципам **Domain Driven Design (DDD)**:

- **Domain Layer**: Бизнес-сущности и логика
- **Application Layer**: Сервисы приложения
- **Infrastructure Layer**: Реализация технических деталей (TCP, storage, POW)
- **Presentation Layer**: Обработка протокола



# Order Service

Демонстрационный сервис заказов на Go. Он читает заказы из Kafka, сохраняет их в PostgreSQL, держит горячие данные в in-memory LRU-кэше и отдаёт HTTP API для чтения заказа по `id`.

baseline - до оптимизазции 
current - после оптимизации 


В этой версии репозитория добавлены:

- воспроизводимые benchmark-ы;
- `net/http/pprof` endpoints для live-профилирования;
- артефакты baseline/current в `backend/perf`;
- оптимизации CPU и памяти для HTTP роутинга;

## Структура

- `backend/cmd/app` — запуск сервиса.
- `backend/cmd/loadtest` — генератор нагрузки по HTTP.
- `backend/internal/application` — сервисный слой.
- `backend/internal/presentation/http/ginapp` — HTTP API и роутинг.
- `backend/internal/infrastructure/repository` — PostgreSQL и in-memory репозитории.
- `backend/perf` — benchmark/profile/trace артефакты до и после оптимизаций.

## HTTP API

- `GET /order/:id` — получить заказ по ID.
- `GET /swagger/index.html` — Swagger UI.
- `GET /debug/pprof/` — список профилей.
- `GET /debug/pprof/profile?seconds=30` — CPU profile.
- `GET /debug/pprof/heap` — heap profile.
- `GET /debug/pprof/trace?seconds=5` — execution trace.

## Запуск

Из корня репозитория:

```bash
docker-compose up -d
cd backend
go test ./...
go run ./cmd/app
```

Минимальный набор переменных окружения:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USERNAME=user
DB_PASSWORD=pass
DB_NAME=orderdb
SSL_MODE=disable

KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=orders
KAFKA_GROUP_ID=order-service-group
KAFKA_MIN_BYTES=1
KAFKA_MAX_BYTES=1048576

HTTP_HOST=0.0.0.0
HTTP_PORT=8000
```

## Нагрузка

Быстрый smoke test:

```bash
cd backend
go run ./cmd/loadtest -base-url http://localhost:8000 -order-id benchmark-order -requests 5000 -concurrency 50
```

Пример live-профилирования под нагрузкой:

```bash
curl http://localhost:8000/debug/pprof/profile?seconds=30 -o cpu.pprof
curl http://localhost:8000/debug/pprof/heap -o heap.pprof
curl http://localhost:8000/debug/pprof/trace?seconds=5 -o trace.out
```

## Benchmark-и

Все команды ниже запускать из `backend/`.

HTTP:

```bash
go test -run '^$' -bench 'BenchmarkHTTPServerOrderLookup(Hit|NotFound|InternalError)$' -benchmem ./internal/di
```

Сервисный слой:

```bash
go test -run '^$' -bench 'BenchmarkOrderServiceGetByID(CacheHit|CacheMiss)$' -benchmem ./internal/application
```

Снять CPU/memory/trace для HTTP path:

```bash
go test -run '^$' -bench BenchmarkHTTPServerOrderLookupHit -benchmem -benchtime=5s \
  -cpuprofile perf/current/http_cpu.pprof \
  -memprofile perf/current/http_mem.pprof \
  -trace perf/current/http_trace.out \
  ./internal/di
```

Сравнить baseline и текущую версию:

```bash
benchstat perf/baseline/http_bench.norm.txt perf/current/http_bench.norm.txt
```

Анализ через trace:

```bash
go tool trace -pprof=sched perf/current/http_trace.out > perf/current/http_sched.pb.gz
go tool trace -pprof=sync perf/current/http_trace.out > perf/current/http_sync.pb.gz
pprof -top perf/current/http_sched.pb.gz
pprof -top perf/current/http_sync.pb.gz
```

## Что было оптимизировано

### 1. Убран лишний access logger из hot path

Раньше сервер создавался через `gin.Default()`, что автоматически вешает request logger и recovery middleware. CPU profile показал, что `gin.LoggerWithConfig.func1` был одним из самых дорогих участков успешного запроса.

Теперь сервер создаётся через `gin.New()` и использует только `gin.Recovery()`. Это убирает заметную долю форматирования строк, чтения IP/headers и лишних аллокаций на каждый запрос.

### 2. Ускорена сериализация ответа

Раньше `response.NewSuccessResponse` и `response.NewErrorResponse` использовали `c.JSON(...)`/`AbortWithStatusJSON(...)`, то есть стандартный gin-path через `encoding/json`.

Теперь ответ сериализуется напрямую через `goccy/go-json` (это быстрая альтернатива стандартного пакета encoding/json), после чего пишется в `c.Writer` как готовый `[]byte`.

Это дало два эффекта:

- исчезла тяжёлая ветка `gin/render.JSON.Render -> encoding/json.Marshal`;
- успешный ответ перестал тащить лишнюю работу `render.writeContentType`.

### 3. Снижены вторичные аллокации

- `parseBrokers` теперь заранее резервирует ёмкость результата.
- `postgres/dto.ToItemModels` и `postgres/dto.ToOrderEntity` заранее резервируют слайсы.
- `inmemory.GetAll` заранее резервирует результат по числу ключей.
- лог о cache miss понижен с `Info` до `Debug`, чтобы miss-path не раздувал CPU и I/O под нагрузкой.

## Результаты

### HTTP benchmark

Baseline был снят до оптимизаций и сохранён в `backend/perf/baseline/http_bench.txt`.
Текущая версия прогнана 10 раз и сохранена в `backend/perf/current/http_bench.txt`.

`benchstat` по нормализованным файлам:

| Benchmark | Baseline | Current | Изменение |
| --- | ---: | ---: | ---: |
| `HTTPServerOrderLookupHit` | `2.896 µs/op` | `1.660 µs/op` | `-42.7%` |
| `HTTPServerOrderLookupNotFound` | `1.245 µs/op` | `551.6 ns/op` | `-55.7%` |
| `HTTPServerOrderLookupInternalError` | `1.299 µs/op` | `648.9 ns/op` | `-50.0%` |
| Geomean latency | `1.673 µs/op` | `840.6 ns/op` | `-49.76%` |

По памяти:

| Метрика | Baseline | Current | Изменение |
| --- | ---: | ---: | ---: |
| Geomean `B/op` | `1.986 KiB` | `1.689 KiB` | `-14.97%` |
| Geomean `allocs/op` | `22.99` | `11.97` | `-47.91%` |

### Service benchmark

- `BenchmarkOrderServiceGetByIDCacheHit`: около `61.67 ns/op`, `0 allocs/op`
- `BenchmarkOrderServiceGetByIDCacheMiss`: около `73.45 ns/op`, `24 B/op`, `1 alloc/op`

## Что показал pprof

### Baseline CPU profile

См. `backend/perf/baseline/http_cpu.pprof`.

Главные узкие места:

- `github.com/gin-gonic/gin.LoggerWithConfig.func1`
- `encoding/json.structEncoder.encode`
- `encoding/json.Marshal`
- `github.com/gin-gonic/gin.(*Context).Render`

Иначе говоря, значимая часть времени уходила не в поиск заказа, а в middleware и JSON-рендеринг.

### Current CPU profile

См. `backend/perf/current/http_cpu.pprof`.

После оптимизаций:

- request logger полностью исчез;
- основная стоимость сосредоточилась в `goccy/go-json` и прямой записи ответа;
- `GetByID` стал значительно “чище”: в нём осталась в основном полезная работа по сериализации структуры заказа.

### Baseline memory profile

См. `backend/perf/baseline/http_mem.pprof`.

Главные источники аллокаций:

- `encoding/json.Marshal`
- `bytes.growSlice`
- `gin/render.writeContentType`
- request logging из `gin`

### Current memory profile

См. `backend/perf/current/http_mem.pprof`.

После изменений:

- `render.writeContentType` и gin access logging ушли из числа главных аллокаторов;
- `allocs/op` сократился почти вдвое.

## Что показал trace

Trace-файлы:

- `backend/perf/baseline/http_trace.out`
- `backend/perf/current/http_trace.out`

PPROF-like trace profiles:

- `backend/perf/baseline/http_sched.pb.gz`
- `backend/perf/baseline/http_sync.pb.gz`
- `backend/perf/current/http_sched.pb.gz`
- `backend/perf/current/http_sync.pb.gz`

Короткий вывод:

- задержки в baseline включал заметную долю времени внутри `gin.LoggerWithConfig`, `encoding/json.Marshal`, `Context.Render` и сопутствующих буферных операций;
- в current задержки сконцентрировались вокруг прямой сериализации ответа;
- sync profile не показал прикладной блокировки на mutex/channel внутри сервиса;

То есть trace подтвердил вывод из `pprof`: проблема была не в блокировках и не в Kafka/PostgreSQL, а в избыточной работе на каждом HTTP-ответе.

## Артефакты

Все собранные материалы лежат в `backend/perf`:

- baseline bench/profile/trace;
- current bench/profile/trace;
- нормализованные benchstat-входы.

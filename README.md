# ФизBuild

Учебный проект на Go для приёма и проверки домашних работ. Студент отправляет
файл или ZIP-архив и получает отчёт в ответ на тот же HTTP-запрос.
Преподаватель может посмотреть сводку по всем сдачам задания.

Проверка эвристическая: одиночный файл должен быть непустым, а ZIP-архив —
корректным и содержать хотя бы один непустой файл.

## Архитектура

Три приложения запускаются отдельными процессами и взаимодействуют синхронно
по HTTP. Клиент обращается к API Gateway.

- **API Gateway** принимает запросы клиентов, координирует сдачу и формирует сводку.
- **Store** регистрирует сдачи и хранит файлы.
- **Analysis** получает файлы из Store, проверяет их и сохраняет отчёты.

## Запуск всей системы без Docker

Нужен Go 1.22 или новее. Из корня репозитория запустите в трёх терминалах:

```sh
make run-store     # или go run ./cmd/store
make run-analysis  # или go run ./cmd/analysis
make run-gateway   # или go run ./cmd/gateway
```

Для Gateway по умолчанию используются `GATEWAY_ADDR=127.0.0.1:8080`,
`STORE_URL=http://127.0.0.1:8081`, `ANALYSIS_URL=http://127.0.0.1:8082`
и `MAX_FILE_SIZE=10485760` (10 МиБ). Задайте одинаковый лимит во всех процессах.

### Swagger UI и OpenAPI

После запуска откройте Swagger UI нужного сервиса. Интерфейс и спецификации
OpenAPI 3.0.3 встроены в приложения. Браузеру не требуется доступ к CDN.

| Сервис | Swagger UI | OpenAPI | Файл в репозитории |
|---|---|---|---|
| Gateway (публичный API) | [Открыть](http://127.0.0.1:8080/swagger/) | [Скачать YAML](http://127.0.0.1:8080/openapi.yaml) | [gateway.yaml](api/gateway.yaml) |
| Store (внутренний API) | [Открыть](http://127.0.0.1:8081/swagger/) | [Скачать YAML](http://127.0.0.1:8081/openapi.yaml) | [store.yaml](api/store.yaml) |
| Analysis (внутренний API) | [Открыть](http://127.0.0.1:8082/swagger/) | [Скачать YAML](http://127.0.0.1:8082/openapi.yaml) | [analysis.yaml](api/analysis.yaml) |

Для демонстрации достаточно [Swagger UI Gateway](http://127.0.0.1:8080/swagger/):

1. Раскройте `POST /api/v1/submissions` → **Try it out**. Укажите `student_id`
   и `assignment_id` (например, `ivanov` и `hw-2`), выберите `testdata/valid.zip`
   и нажмите **Execute**. Ожидается `201` и `report.status: PASSED`.
2. Скопируйте `submission.id` из ответа в `GET /api/v1/submissions/{id}/report`.
   Для скачивания через `GET /api/v1/artifacts/{id}` используйте `submission.artifact_id`.
3. Сдайте `testdata/corrupted.zip` по тому же заданию. Ожидается `201` и `FAILED`.
4. В `GET /api/v1/assignments/{id}/reports` укажите `hw-2`. В сводке будут видны
   обе попытки и все предыдущие сдачи этого задания.

### Сдача через Gateway

```sh
api=http://127.0.0.1:8080/api/v1
curl -i "$api/submissions" \
  -F student_id=ivanov -F assignment_id=hw-2 -F file=@README.md
curl "$api/assignments/hw-2/reports"
```

Gateway передаёт файл и метаданные в Store. Получив идентификаторы сдачи и
артефакта, вызывает `PUT /reports/{submission_id}` в Analysis. Analysis скачивает
файл из Store и сохраняет результат. Ответ Gateway — `201 Created` с объектами
`submission` и `report`, в том числе при `report.status = FAILED`.

| Метод и путь относительно `/api/v1` | Результат |
|---|---|
| `POST /submissions` | Сохранить работу и получить отчёт |
| `GET /submissions/{id}` | Сдача и метаданные артефакта |
| `GET /artifacts/{id}` | Скачать файл по `submission.artifact_id` |
| `GET /submissions/{id}/report` | Отчёт либо `NOT_ANALYZED` для сдачи без отчёта; `404` для неизвестной сдачи |
| `POST /submissions/{id}/analyze` | Проверить сохранённую работу или получить существующий отчёт |
| `GET /assignments/{id}/reports` | Счётчики `summary` и все попытки `submissions` |

`GET /health` доступен на каждом сервисе без префикса `/api/v1`.

Сводка объединяет два списка по `submission_id`: сдачи из Store и отчёты из
Analysis. Каждая попытка учитывается отдельно. Если отчёта нет, `status` равен
`NOT_ANALYZED`, а `success` — `null`. При недоступности одного из сервисов
Gateway возвращает ошибку вместо неполной статистики.

### Восстановление после сбоя

1. Остановите Analysis и отправьте работу через Gateway. Если Store подтвердил
   сохранение, ответ `503` содержит `submission` и `retry_url`.
2. Запустите Analysis снова. Подставьте значение `retry_url` в команду:

   ```sh
   curl -X POST http://127.0.0.1:8080/api/v1/submissions/SUBMISSION_ID/analyze
   ```

3. Запросите сводку. Повторный запуск анализа не создаёт новую сдачу или
   второй отчёт. Повторный `POST /submissions`, напротив, создаёт новую попытку.

Если Store не подтвердил сохранение, Gateway не запускает анализ и не повторяет
загрузку автоматически. При таймауте записи неизвестно, успел ли Store сохранить
работу. Уже готовые отчёты доступны из Analysis и при остановленном Store.

Gateway возвращает `503` при недоступности сервиса, `504` при таймауте и `502`
при некорректном ответе. Бюджет запроса — 30 секунд, на метаданные отводится
3 секунды, на передачу файла — 10, на анализ — 15. Заголовок `X-Request-ID`
передаётся по цепочке HTTP-вызовов и записывается в журналы всех трёх сервисов.

## Запуск Store

Из корня репозитория выполните `go run ./cmd/store` или `make run-store`.
Store автоматически создаст базу SQLite и каталог артефактов. Для запуска
достаточно Go 1.22 или новее.

| Переменная окружения | По умолчанию |
|---|---|
| `STORE_ADDR` | `127.0.0.1:8081` |
| `STORE_DB_PATH` | `./data/store/store.db` |
| `ARTIFACTS_DIR` | `./data/store/artifacts` |
| `MAX_FILE_SIZE` | `10485760` байт (10 МиБ) |

Пример сдачи через внутренний API Store:

```sh
curl -i http://127.0.0.1:8081/submissions \
  -F student_id=ivanov -F assignment_id=hw-2 -F file=@README.md
```

Ответ `201 Created` содержит объекты `submission` и `artifact`. Store принимает
в том числе пустые файлы: проверка содержимого относится к Analysis.

| Метод и путь | Результат |
|---|---|
| `GET /health` | Статус процесса |
| `GET /submissions/{id}` | Сдача и метаданные файла по `submission.id` |
| `GET /assignments/{id}/submissions` | Массив сдач по заданию, например `hw-2` |
| `GET /artifacts/{id}` | Содержимое файла по `artifact.id` |

## Запуск Analysis

Оставьте Store запущенным. Во втором терминале из корня репозитория выполните
`go run ./cmd/analysis` или `make run-analysis`. Отчёты хранятся в отдельной БД.

| Переменная окружения | По умолчанию |
|---|---|
| `ANALYSIS_ADDR` | `127.0.0.1:8082` |
| `ANALYSIS_DB_PATH` | `./data/analysis/analysis.db` |
| `STORE_URL` | `http://127.0.0.1:8081` |
| `MAX_FILE_SIZE` | `10485760` байт (укажите тот же лимит, что и у Store) |

После загрузки `README.md` из примера выше подставьте `submission.id` и
`artifact.id` из ответа Store:

```sh
curl -i -X PUT http://127.0.0.1:8082/reports/SUBMISSION_ID \
  -H 'Content-Type: application/json' \
  -d '{"assignment_id":"hw-2","artifact_id":"ARTIFACT_ID","original_name":"README.md"}'
```

Analysis скачивает файл из Store по `GET /artifacts/{id}`. Для имён с суффиксом
`.zip` (без учёта регистра) проверяет читаемость архива и наличие непустого
файла. Лимиты архива: 1000 записей и 50 МиБ распакованных данных.

| Метод и путь | Результат |
|---|---|
| `PUT /reports/{submission_id}` | `201` и новый отчёт либо `200` и сохранённый отчёт |
| `GET /reports/{submission_id}` | Отчёт по сдаче или `404`, если отчёта нет |
| `GET /assignments/{id}/reports` | Массив готовых отчётов по заданию |
| `GET /health` | Статус процесса |

`PASSED` и `FAILED` — результаты завершённой проверки. Если Store недоступен
(`503`) или не ответил за 10 секунд (`504`), новый отчёт не создаётся.
После восстановления Store повторите `PUT`. Уже сохранённые отчёты доступны
без обращения к Store.

## Разработка

Команды Make выполняются из корня репозитория:

```sh
make fmt               # форматирование Go-кода
make vet               # статический анализ
make test              # все тесты, включая интеграционные
make test-integration  # только сквозные сценарии, без кеша результатов
```

### Сквозные тесты и демонстрационные файлы

`make test-integration` (или `go test -count=1 ./tests/integration`) запускает
три HTTP-сервера на свободных локальных портах в одном тестовом процессе.
Тесты используют временные базы SQLite и каталог артефактов. Вручную запускать
сервисы не нужно. Проверяются сдача через Gateway, скачивание файла, отчёты,
сводка по заданию, отказ и восстановление каждого бизнес-сервиса,
повторная проверка без дубликатов и сохранность данных после перезапуска.

Файлы из `testdata/` используются в тестах и подходят для ручной демонстрации:

| Файл | Ожидаемый статус | Причина |
|---|---|---|
| `valid.zip` | `PASSED` | Содержит непустой README.md |
| `empty.zip` | `FAILED` | Корректный архив без записей |
| `empty-files.zip` | `FAILED` | Все файлы внутри пустые |
| `corrupted.zip` | `FAILED` | Повреждена структура ZIP |
| `non-empty.txt` | `PASSED` | Непустой файл |
| `empty.txt` | `FAILED` | Файл размером 0 байт |

Пример для запущенной системы:

```sh
curl -i http://127.0.0.1:8080/api/v1/submissions \
  -F student_id=ivanov -F assignment_id=hw-2 -F file=@testdata/corrupted.zip
```

Для этого примера ожидается HTTP `201 Created` и `report.status` равный `FAILED`:
сдача и отчёт сохранены, но архив не прошёл проверку.

# API, таблицы и миграции

Новые операции продолжают стиль `server/router/api.go`. Префикс `/api`. Параллельный `/api/v2` не заводится, пока нет ломающего изменения контракта.

Старые маршруты сохраняют тела и коды. Изменение старого контракта записывается в секцию CloudyFlow корневого `CHANGELOG.md`.

Идентификаторы ниже — проектные. Перед добавлением маршрута нужно ещё раз открыть `server/router/api.go`: если такое имя уже занято, берётся соседний путь, а этот файл обновляется.

## Что уже есть и остаётся

Опора для новых прав и списков:

- `GET /api/user/feed`
- `POST /api/repos/:repo_id/pipelines` — новый запуск. Событие `manual`, поле `SelectedWorkflow` запускает один workflow и его жёсткие зависимости
- `POST /api/repos/:repo_id/pipelines/:number` — restart, новый pipeline с `Parent`
- `POST .../pipelines/:number/cancel`
- `POST .../pipelines/:number/approve` и `.../decline` — protected pipeline в `blocked`, права push
- `DELETE .../pipelines/:number` — admin репозитория
- логи `GET` и `DELETE`, SSE `GET /api/stream/logs/:repoId/:pipeline/:step`
- `GET /api/queue/info`, pause и resume очереди
- агенты `/api/agents`
- секреты, реестры, cron
- фильтр списка pipeline: `before`, `after`, `branch`, `events`, `ref`, `status`

Права по-прежнему `session.MustPull`, `MustPush`, `MustAdmin` и admin инстанса, пока нет таблицы ролей.

## Сегменты и play

Маршруты пакета P2.6. Кнопка play и skip — на странице пайплайна, пакет P2.7.

| Метод и путь | Кто | Поведение |
|---|---|---|
| `GET /api/repos/:repo_id/pipelines/:number/segments` | pull | Список сегментов этого pipeline. Поля: id, workflow, index, kind (`auto`, `manual`, `approval`), state, blocking, optional, protected, reason, attempt, started, finished, message, timeout_at, step_names, схема inputs. Secret input не входит |
| `POST .../segments/:segment_id/play` | push, для `protected` — admin | Из `waiting` создаёт одну попытку. Approval без агента сразу завершает сегмент |
| `POST .../segments/:segment_id/skip` | те же права | Только `optional: true` |
| `POST .../segments/:segment_id/cancel` | push | Ожидание или выполняемая попытка этого сегмента |
| `POST .../segments/:segment_id/retry` | push | Новая попытка после `failure` или `error`. История попыток сохраняется |

Заголовок `Idempotency-Key` обязателен для play, skip и retry. Повтор с тем же ключом и тем же телом возвращает тот же объект попытки и тот же код, что первый успешный запрос. Другое тело с тем же ключом — `409`. Повтор без ключа при уже живой попытке — `409`.

Тело play:

```json
{
  "inputs": {
    "environment": "staging"
  }
}
```

Схема inputs приходит в GET сегмента: имя, тип (`string`, `boolean`, `integer`, `select`, `multi-select`, `secret`), `required`, `options`, `default`. Для `secret` клиент шлёт значение один раз. Последующие GET его не содержат. Сервер сверяет типы до постановки в очередь и при ошибке не создаёт попытку.

Ошибки — тем же JSON, которым Gin-обработчики Woodpecker уже отвечают на 400 и 409. Новый формат ошибки не изобретается.

OpenAPI: комментарии swaggo на обработчиках, генерация тем же путём `cmd/server/openapi`. CLI в `cmd/cli` получает `play` и `skip` только после того, как эти маршруты покрыты тестом.

## Очередь для человека

К существующему `GET /api/queue/info` добавляются поля причины, когда пакет P5.4 готов: `labels`, `concurrency`, `dependency`, `queue_paused`, `resource_lock`. Пока поля нет в ответе, UI причину не рисует.

Пользователь без admin инстанса видит задачи репозиториев, где у него есть pull. Чужие задачи в этот ответ не попадают.

## Артефакты

Пакет P3.1.

| Метод и путь | Кто |
|---|---|
| `GET /api/repos/:repo_id/pipelines/:number/artifacts` | pull |
| `GET .../artifacts/:artifact_id` | pull, метаданные |
| `GET .../artifacts/:artifact_id/raw` | pull, тело файла |
| `DELETE .../artifacts/:artifact_id` | admin репозитория |

В метаданных: путь внутри шага, размер, sha256, шаг, номер попытки, `expires_at`, признак распознанного отчёта. Нераспознанный файл скачивается как есть.

Загрузка идёт с агента по gRPC или внутреннему вызову хранилища, не произвольным POST из браузера в обход квоты. Если браузеру нужна загрузка, у неё те же квоты и права push, и это отдельное решение пакета, а не дыра в агентском пути.

Отчёты JUnit, coverage, SARIF, SBOM и plan summary — вложенный объект отчёта. `parsed: false` означает «файл лежит, разбор не удался». Pipeline из-за этого не меняет статус.

## Кеш

Отдельный префикс ключей и отдельная таблица. Маршруты очистки:

- `DELETE /api/repos/:repo_id/caches/:cache_id` — admin репозитория
- `DELETE /api/repos/:repo_id/caches` — очистка репозитория, admin

Чтение кеша из pipeline делает агент. Untrusted pipeline (`FromFork` и аналогичный признак недоверенного PR) не получает объект, записанный trusted-запуском. Промах кеша не валит шаг.

## Include и предпросмотр

Пакет P3.4 и P3.5.

`POST /api/repos/:repo_id/lint` принимает YAML или ссылку на commit, который сервер уже может прочитать через forge. Ответ: ошибки lint, шаги, причины skip, рёбра `depends_on`. В очередь ничего не ставится.

Внешний include сервер читает через forge API от имени пользователя запуска. Произвольный URL из YAML не запрашивается.

## Окружения

Пакет P4. `Pipeline.DeployTo` и событие `deployment` остаются запуском pipeline. Они не становятся этой таблицей сами.

| Метод и путь | Кто |
|---|---|
| `GET /api/repos/:repo_id/environments` | pull |
| `POST /api/repos/:repo_id/environments` | admin |
| `PATCH .../environments/:name` | admin |
| `GET .../environments/:name/deployments` | pull |
| `POST .../environments/:name/deployments/:id/approve` | push, с учётом запрета самоподтверждения |
| `POST .../environments/:name/deployments/:id/reject` | push |
| `POST .../environments/:name/deployments/:id/rollback` | push |

Rollback создаёт новый pipeline по сценарию, записанному в окружении или в исходном деплое, и строку deployment с типом `rollback`. Ответ содержит номер нового pipeline. Restart старого pipeline этот тип не получает.

Lock: второй деплой в окружение с включённым lock получает `pending` и причину `resource_lock` либо ошибку, если политика окружения — не ждать. Ожидание не занимает слот агента. У ожидания есть срок, после которого деплой `canceled` с причиной timeout.

## Агенты, секреты, аудит, роли

Существующие `POST/PATCH/DELETE /api/agents` не ломаются.

Новые действия появляются вместе с сервером:

- pause и drain агента — admin инстанса или владелец user-агента, по тем же правилам, кто уже может менять агента;
- ротация токена возвращает новый токен один раз и пишет hash так же, как миграция 033;
- `GET /api/repos/:repo_id/audit` и admin-лента аудита — pull для репозитория, admin инстанса для всей установки. В записях нет значений секретов.

Секрет после `POST` по-прежнему не читается обратно. Новые флаги `masked` и `protected` — поля записи, не новые публичные значения.

Роли шести имён включаются маршрутами назначений только в пакете P5.5. До миграции назначений сервер проверяет pull, push и admin.

## Таблицы

Имена в стиле xorm, как у `steps`: явный `TableName`, внешние ключи полями `*_id`, JSON-списки типом `json`. Каскад на уровне приложения такой же, как у существующих удалений pipeline: удаление pipeline удаляет его сегменты, попытки и решения.

### `workflow_segments` — миграция 034

| Колонка | Смысл |
|---|---|
| id | pk |
| pipeline_id | индекс |
| workflow_id | workflow-файл |
| position | порядковый номер внутри workflow |
| kind | `auto`, `manual`, `approval` |
| state | состояния из [06-execution-and-state.md](06-execution-and-state.md) |
| blocking | bool |
| optional | bool |
| protected | bool |
| reason | текст причины, без секретов |
| timeout_at | unix, пусто если нет |
| step_names | json, имена step этого сегмента |
| depends_on | json, позиции сегментов, которые должны успешно завершиться раньше |
| attempt | текущий номер попытки |
| workspace_key | ключ объекта хранилища, пусто если не записан |
| started, finished | unix |
| error | TEXT |

Уникальность: `(pipeline_id, workflow_id, position)`.

Индекс по `(state)` для восстановления `waiting` на старте сервера.

### `segment_attempts` — миграция 034

| Колонка | Смысл |
|---|---|
| id | pk |
| segment_id | индекс |
| number | номер с 1 |
| agent_id | кто взял, пусто у approval |
| state | состояние попытки |
| idempotency_key | строка клиента |
| started, finished | unix |
| started_commands | bool, команды пользователя уже начаты |

Уникальность: `(segment_id, number)` и `(segment_id, idempotency_key)` для непустого ключа.

### `manual_decisions` — миграция 034

Кто нажал play, skip или cancel: `segment_id`, `attempt_id`, `user_id`, `action`, `comment`, `created`. Inputs без secret-значений — отдельная JSON-колонка имён и несекретных значений.

### `audit_events` — миграция 035

Пишется начиная с P2.6, даже если экрана ещё нет.

`created`, `actor_user_id`, `action`, `repo_id`, `object_type`, `object_id`, `result`, `request_id`, `meta` json. В `meta` нельзя класть значения секретов, токены и тела secret input.

### `artifacts` и `artifact_reports` — миграция 036

Артефакт: `repo_id`, `pipeline_id`, `step_id`, `attempt`, `path`, `size`, `sha256`, `storage_key`, `expires_at`, `created`.

Отчёт: `artifact_id`, `kind`, `parsed`, `summary` json, `error`.

### `caches` — миграция 037

`repo_id`, `key`, `storage_key`, `size`, `trusted`, `expires_at`, `created`. Уникальность `(repo_id, key)`.

### `environments`, `deployments`, `deployment_approvals`, `resource_locks` — миграция 038

Окружение уникально по `(repo_id, name)`. Деплой ссылается на pipeline и commit. Approval уникален по `(deployment_id, user_id)`. Lock уникален по живому держателю `(repo_id, name)`.

### Флаги секретов — миграция 039

К существующей таблице секретов добавляются `masked` и `protected`, если этих колонок ещё нет на момент пакета. Значения не переписываются. Старые строки остаются читаемыми агентом по сегодняшним правилам.

### `role_assignments` — миграция 040

`user_id`, `scope_type` (`instance`, `org`, `repo`), `scope_id`, `role`. Пока у пользователя нет строки, действуют прежние флаги `pull`, `push`, `admin`.

Номера сдвигаются только если к моменту пакета в дереве уже есть более новая миграция форка. Следующий номер всегда на единицу больше последней записи в `migrationTasks`. На базе `f268900` последняя — `033_add_agent_token_hash`, id `add-agent-token-hash`.

## Как добавлять миграцию

Файл `server/store/datastore/migration/034_<имя>.go`. Строковый `ID` уникален и не переименовывается после попадания пользователям. Функция `MigrateSession` вызывает `sess.Sync` на локальной структуре, как `033_add_agent_token_hash.go`.

Запись добавляется в конец среза `migrationTasks` в `migration.go`. Старые функции в срезе не редактируются. Миграция 024 уже удалялась миграцией 031. Этот приём не повторять.

Тест рядом, по образцу `033_add_agent_token_hash_test.go`, на sqlite. MySQL и Postgres прогоняются там, где сервисы есть. Нет сервиса — в [04-status.md](04-status.md) пишется, какой драйвер не проверялся.

Откат миграции вниз не обещается, если xormigrate-задача его не содержит. До первой разрушительной миграции в том же изменении лежит описание backup и restore. Добавление колонок и таблиц к этому порогу не относится. Удаление колонки и переписывание строк — относится.

## Хранилище

Интерфейс живёт в `server/services/storage` и используется и workspace сегментов, и артефактами, и кешем.

Операции: записать поток с лимитом размера, прочитать, удалить. Ключ назначает сервер. Путь, который прислал YAML, в ключ хранилища не подставляется как есть: он хранится в метаданных для показа человеку.

Первая реализация — локальный каталог сервера, путь из конфигурации сервера. Вторая — S3-совместимый endpoint, включая MinIO. Выбор backend — конфигурация процесса, не поле в каждом YAML. Обязательного Redis и отдельного сервиса очереди нет.

Квота считается по сумме `size` артефактов репозитория и, когда появится организация, по сумме её репозиториев. Превышение отклоняет запись, шаг получает ошибку загрузки, а не усечённый файл.

Фоновая очистка просроченных объектов запускается в том же процессе сервера, рядом с существующими фоновыми задачами.

## Фильтры списка

Пакет UI-4 расширяет `PipelineFilter` недостающими полями из R5.1: автор, SHA, окружение. Каждое поле добавляется вместе с условием в store. Клиент не скачивает полный список, чтобы отфильтровать его в памяти.

Пагинация остаётся той, что уже есть у списков pipeline.

# Статус форка

Дата среза: 2026-11-30. База: `f268900b824309eafc5af0a7911987697080d0f1`.

Язык пайплайна с этого среза — CloudyFlow, не диалект Woodpecker. Правила: [11-pipeline-language.md](11-pipeline-language.md).

## Язык файла, после отказа от совместимости

Статус разбора: ключи `needs` и `approval` принимаются. Ключи `depends_on` и `manual` в файле отклоняются, а не игнорируются. Lint без флага исполнения и компилятор по-прежнему не дают такому шагу уйти в обычный контейнер: play снимает границу отдельно, см. пакет P2.6. Архив workspace между сегментами записывается отдельно, см. пакет P2.5.

Прогон в контейнере `golang:1.27`, `CGO_ENABLED=0`:

```text
go test -count=1 ./pipeline/frontend/yaml/... ./pipeline/frontend/builder/ ./server/services/config/ ./server/pipeline/
```

Пакеты `yaml`, `compiler`, `linter`, `schema`, `segments`, `types`, `builder`, `server/services/config` и `server/pipeline` прошли. `server/api` с `-tags test` и `CGO_ENABLED=1`, тест `TestGetRepoWorkflows`, прошёл. Фронт: `vue-tsc --noEmit` прошёл, eslint по изменённым экранам входа, версии и оболочки прошёл. Страницу входа в браузере с живым сервером не открывали: нет forge.

Что выпрямлено в этом проходе:

- Файл больше не пишет зависимость как `depends_on` и ожидание как `manual`. Черновик держали, чтобы старый файл Woodpecker не менял поведение. Парсер при этом молча выбрасывал неизвестный ключ, так что переименование без явного отказа сломало бы порядок шагов.
- Сервер по умолчанию ищет `.cloudyflow/`, `cloudyflow.yaml`, `cloudyflow.yml`. Путь, заданный у репозитория, не переписывается.
- Вход, заголовок вкладки и страница версии больше не представляются как Woodpecker и не сверяют номер с `woodpecker-ci.org`. Ссылка из шапки на документацию Woodpecker убрана.

Что сознательно осталось от движка, а не от диалекта файла: JSON поле `depends_on` у step и workflow, вид сегмента `manual`, бинарник `woodpecker-cli`, каталог `.woodpecker/` в этом репозитории как CI самого проекта. Второго синтаксиса файла нет.

## Сделано

### Интерфейс, пакет UI-1

Статус графа: Tested. Статус оболочки и страниц обзора: Implemented. Браузерный проход залогиненного приложения не делался: нет поднятого сервера и forge.

Что появилось:

- Оболочка `web/src/components/layout/shell/WorkspaceShell.vue`. Шапка фиолетовая, боковая панель, пункты только на живые маршруты. `Navbar.vue` больше не монтируется, файл оставлен.
- Главная `/` — `web/src/views/Overview.vue`. Счётчики и список из `GET /api/user/feed`. На экране написано, что это лента, не вся история.
- `/pipelines` — `web/src/views/Pipelines.vue`, та же лента.
- Страница pipeline по умолчанию показывает граф и таблицу. Прежний список шагов включён переключателем и помнит выбор в `localStorage` ключе `cloudyflow:pipeline-view`.
- Раскладка: `web/src/lib/pipelineGraph.ts`. Без `depends_on` шаги идут цепочкой. С `depends_on` колонки совпадают с правилом компилятора. Зависимость workflow соединяет выходы и входы. Цикл не роняет экран: шаги рисуются цепочкой.
- Таблица jobs фильтрует уже загруженные шаги и ищет по имени на клиенте.
- Клик выбирает step и открывает существующий `PipelineLog.vue`.
- Подтверждение protected pipeline и бейдж ожидания остались на реальном статусе `blocked`.
- Акцент темы сменён на фиолетовый.

Прогнанные команды в `web/` (Node 24.19.0, `corepack pnpm` 12.23.0):

- `pnpm typecheck` — успешно
- `pnpm lint` при `CI=true` — успешно
- `pnpm format:check` — успешно
- `pnpm test` — 14 файлов, 110 тестов, успешно
- `pnpm build` — успешно

Отдельные тесты раскладки и клика: `web/src/lib/pipelineGraph.test.ts`, `web/src/components/repo/pipeline/PipelineGraph.test.ts`.

### Интерфейс, пакет UI-2 и поиск по логу

Статус графа и шкалы: Tested. Статус поиска по логу и дедупликации строки потока: Tested. Браузерный проход залогиненного приложения по-прежнему не делался.

Что появилось:

- Карточки графа стоят по координатам `layoutPipeline`. Кривая соединяет карточку-источник с карточкой-целью, в том числе если зависимость перешагивает колонку. Рёбра выбранного шага подсвечиваются.
- Масштаб через CSS `transform`, от 70% до 150%.
- Режим «Шкала» берёт `started` и `finished`. Шаг без этих полей остаётся без полосы. У ещё идущего шага конец полосы — текущее время, переданное в расчёт.
- В журнале есть поиск по тексту и регулярному выражению, следующее и предыдущее совпадение. Запрос не вставляется в HTML строки. Повтор события с тем же номером строки не добавляет вторую строку.
- Статусы страницы pipeline уже приходят из `useEvents`: сервер публикует дерево workflow, store его подхватывает. Отдельный транспорт не добавлялся.

Прогон в `web/` после этих правок: `pnpm test` — 15 файлов, 123 теста, успешно. `eslint` по затронутым файлам при `CI=true` — без предупреждений. `prettier --check` по ним — успешно. `vue-tsc --noEmit` на этом срезе прошёл до правки регулярного выражения в `useId`; после неё повторно гонялся eslint затронутых файлов.

### Сегменты, пакет P2.1

Статус: Tested на юнит-тестах. Очередь, парсер YAML и кнопка play не менялись.

Пакет `pipeline/frontend/yaml/segments` режет шаги по правилам из `project/06-execution-and-state.md`. Workflow без `manual` остаётся одним сегментом. Поле `manual` в парсер не добавлялось.

Прогон, Go 1.27.0 из локального SDK:

```text
go test ./pipeline/frontend/yaml/compiler/ ./pipeline/frontend/yaml/segments/
ok  go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/compiler
ok  go.woodpecker-ci.org/woodpecker/v3/pipeline/frontend/yaml/segments
```

### Синтаксис manual, пакет P2.2

Статус: Tested на разборе, lint и отказе компилятора. Очередь по-прежнему не ставит сегмент отдельно, кнопки play нет.

Поле `manual` принимается на workflow и на step как `true` или объект. `inputs` разбираются рядом. `blocking` вместе с `optional` отвергается при разборе. Конфиг без этих полей линкуется как раньше.

Пока планировщик не режет задачу, lint без `WithManualExecution` и `Compiler.Compile` отклоняют конфиг, в котором manual включён. Иначе шаг запустился бы сразу. Сервер этот флаг не включает.

Прогон:

```text
go test ./pipeline/frontend/yaml/types/ ./pipeline/frontend/yaml/linter/ ./pipeline/frontend/yaml/linter/schema/ ./pipeline/frontend/yaml/compiler/ ./pipeline/frontend/yaml/segments/
```

Все перечисленные пакеты прошли.

### Таблицы сегментов, пакет P2.3

Статус: Tested на sqlite. MySQL и Postgres в этом окружении не поднимались.

Миграция `034`, id `add-workflow-segments`, добавляет `workflow_segments`, `segment_attempts` и `manual_decisions`. Уникальность `(pipeline_id, workflow_id, position)` и `(segment_id, number)`. Колонка `depends_on` хранит позиции сегментов, которые должны завершиться раньше. Пустой `idempotency_key` уникальным индексом не закрыт: в SQLite пустая строка тоже занимает значение, и второй сегмент без ключа не записался бы. Непустой ключ проверяет приложение в P2.6.

На старте сервер читает сегменты в состоянии `waiting` и пишет в лог, сколько их осталось. `model.WaitingSegments` только отбирает эти строки. Задачу очереди функция не создаёт.

Прогон:

```text
go test ./server/model/ -run TestWaitingSegmentsKeepsOnlyWaitingRows
ok  go.woodpecker-ci.org/woodpecker/v3/server/model

docker run --rm -v <репозиторий>:/src -w /src -e CGO_ENABLED=1 golang:1.27 go test -count=1 ./server/store/datastore/migration/ -run TestAddWorkflowSegments
ok  go.woodpecker-ci.org/woodpecker/v3/server/store/datastore/migration
```

На хосте без gcc тот же тест миграции падает: `mattn/go-sqlite3` собран с `CGO_ENABLED=0`. `go build ./cmd/server/ ./server/store/datastore/` проходит. `go test -count=0 ./server/store/mocks/` собирает mock, который закрывает интерфейс `store.Store`.

Очередь на этом срезе ещё ставила одну задачу на workflow. Следующий пакет это меняет.

### Очередь сегментов, пакет P2.4

Статус: Tested на юнит-тестах планировщика и сборщика. MySQL и Postgres не проверялись. Перезапуск очереди со снимком задач в sqlite на хосте без CGO не запускается: драйвер `sqlite3` без gcc не регистрируется.

Workflow без `manual` по-прежнему одна задача с прежним id, равным id workflow. Workflow с `manual` в середине даёт одну задачу на готовый автоматический сегмент до границы. Шаги `approve` и `deploy` в эту задачу не попадают. Пока workflow сам стоит на `manual`, задач нет.

Идентификатор сегментной задачи — `workflowId:segmentId:attempt`. Тот же attempt даёт тот же id, очередь не кладёт вторую копию. Новый attempt — новый id. Компилятор по-прежнему отклоняет конфиг, в котором manual дошёл до `Compile`. Сборщик вырезает неготовые шаги до компиляции.

Когда агент завершает первую задачу, сегмент становится `success`, следующий manual переходит в `waiting`, workflow остаётся `pending`. Кнопки play нет, следующий сегмент в очередь не ставится. Успех сегмента, за которым есть продолжение, теперь ещё требует записанный архив workspace, см. P2.5. Без архива сегмент становится `error`, и manual остаётся `pending`.

Прогон:

```text
go test -count=1 ./pipeline/frontend/builder/ ./pipeline/frontend/yaml/compiler/ ./pipeline/frontend/yaml/linter/ ./pipeline/frontend/yaml/segments/ ./server/pipeline/ ./server/model/ ./server/rpc/
```

Эти пакеты прошли. `go test ./server/queue/ -skip TestWithTaskStoreRestart` прошёл. `TestWithTaskStoreRestart` без CGO падает на отсутствии драйвера sqlite.

### Workspace между сегментами, пакет P2.5

Статус: Tested на фиктивном backend и на локальном каталоге хранилища. Docker для этого прогона не нужен был и не использовался. MySQL и Postgres не участвуют: новая таблица не добавлялась, колонка `workspace_key` уже есть в миграции 034.

Интерфейс `server/services/storage`: записать поток с лимитом, прочитать, удалить. Реализация этой поставки — каталог на диске. Ключ вида `workspaces/{pipeline}/{workflow}/{position}` собирает сервер. Путь из YAML в ключ не подставляется.

Агент после успешных шагов пакует каталог workspace и кладёт zip в этот ключ до сигнала Done. Следующий сегмент распаковывает архив до пользовательских шагов. Лимит файлов и несжатого размера приходит в задаче с сервера (`WOODPECKER_WORKSPACE_MAX_FILES`, `WOODPECKER_WORKSPACE_MAX_BYTES`), а не константой агента. Распаковка отвергает абсолютный путь, `..`, обратный слэш и symlink. При нарушении каталог назначения удаляется, сегмент не продолжается.

Если объект не записан, `RecordWorkspace` переводит сегмент в `error`. Зависимый manual остаётся `pending` и в `waiting` не переходит. Пустой workspace следующим шагам не отдаётся.

Агент и сервер в этой поставке видят один каталог `WOODPECKER_STORAGE_PATH`. Запись на той же машине — это файл в этом каталоге, отдельной закачки по сети нет. Без общего каталога агент не начинает шаги сегмента, которому нужен архив. Backend `local` и фиктивный `dummy` отдают каталог workspace процессу агента. Docker и Kubernetes такого каталога не отдают: сегмент с передачей на них завершается `error`, а не пустым деревом.

Прогон в контейнере `golang:1.27`, `CGO_ENABLED=0`:

```text
go test -count=1 ./server/services/storage/ ./pipeline/workspace/ ./server/pipeline/ ./cmd/agent/core/
go test -tags test -count=1 ./pipeline/workspace/ ./pipeline/backend/dummy/ ./pipeline/runtime/
```

Все перечисленные пакеты прошли. Во втором прогоне `TestDummySegmentPassesAFileToTheNextSegment` и `TestFailedWorkspaceUploadDoesNotStartTheNextSegment`. `cmd/server` и `server/rpc` собрались (`go test -run "^$"`); тесты RPC этим прогоном не исполнялись. Образ сервера не собирался.

### P2.6. Play, skip, timeout, идемпотентность

Статус: Tested на sqlite. MySQL и Postgres не участвуют. Колонки `message`, `wait_timeout`, `inputs` и `request_hash` добавляет `syncAll` при старте, миграция 034 не менялась. Таблица `audit_events` — миграция 035, id `add-audit-events`. Это новая таблица, старые строки не переписываются.

`GET /api/repos/:repo_id/pipelines/:number/segments` отдаёт сегменты. В списке есть схема inputs. Значение secret туда не входит и в `manual_decisions` не пишется. `POST .../play`, `.../skip` и `.../retry` требуют заголовок `Idempotency-Key`. Тот же ключ и то же тело возвращают ту же попытку. Другое тело с тем же ключом — 409. Повтор без ключа при живой или уже успешной попытке — 409.

Play из `waiting` создаёт одну попытку. Approval без шага агента сразу становится `success` и открывает следующий сегмент: автоматический переходит в `queued`. Ручной шаг с `image` тоже становится `queued`. Задача в очередь ставится, если у сервера есть scheduler и сохранённый файл пайплайна компилируется. Без scheduler строка остаётся `queued`, пустая задача не создаётся. Skip принимается только при `optional: true`. Отмена и истёкший `approval.timeout` ставят `canceled` и причину `canceled` или `timeout`. Зависимый blocking-сегмент закрывается вместе с ним. Optional, который от него не зависит, остаётся `waiting`. Protected play и skip проверяет сервер: нужен admin репозитория.

Успешные play, skip, cancel, retry и timeout пишут `audit_events`. Отказ protected тоже пишется, с результатом `denied` и без попытки. В `meta` нет значений inputs. Повтор с тем же ключом новую запись не добавляет. Экрана аудита нет, это P5.1. Кнопки в интерфейсе ещё нет, это пакет P2.7.

Прогон в контейнере `golang:1.27`:

```text
CGO_ENABLED=0 go test -count=1 ./server/pipeline/ ./pipeline/frontend/yaml/segments/ ./pipeline/frontend/builder/ ./pipeline/frontend/yaml/types/
CGO_ENABLED=1 go test -count=1 ./server/store/datastore/migration/ -run TestAddAuditEvents
CGO_ENABLED=1 go test -tags "test sqlite" -count=1 ./server/api/ -run TestSegmentPlaySkipCancelAndTimeout
```

Первая команда прошла на разборе и исполнении сегментов. После таблицы audit заново прошли `./server/pipeline/`, `TestAddAuditEvents` и HTTP-тест. HTTP-тест покрывает R2.3, R2.4, R2.5, R2.8, R2.10, R2.12 и R2.13. Чтение списка не ставит ожидающий сегмент в очередь. Полный перезапуск процесса в этом прогоне не повторялся. `cmd/server` собрался с `-tags external_web`. Команды CLI `play` и `skip` не добавлялись. Образ сервера этим прогоном не пересобирался.

### P2.7. Кнопка в интерфейсе

Статус: Tested на компоненте. Живую страницу пайплайна в браузере не открывали: в запущенном образе нет этого интерфейса и нет пайплайна с ожидающим сегментом.

Над графом и списком шагов появляется блок, только если сегмент в состоянии `waiting`, запрос ещё не вернулся или запрос упал. Пустой список блок не рисует. Play есть у пользователя с push, а для `protected` ещё и с admin. Optional дополнительно имеет skip. Диалог строится по схеме inputs: secret — поле password и в текст экрана не попадает. Approval пишет, что контейнер не запускается. Пока запрос идёт, повторный клик не шлёт второе тело. Повтор того же тела после ошибки использует тот же `Idempotency-Key`.

Прогон из `web/`:

```text
vitest run src/lib/segmentPlay.test.ts src/components/repo/pipeline/PipelineWaiting.test.ts src/lib/pipelineGraph.test.ts src/components/repo/pipeline/PipelineGraph.test.ts
vue-tsc --noEmit
```

Тесты и проверка типов прошли.

### P2.8. Рестарт и потеря агента

Статус: Tested на хранилище и на очереди. Процесс `cloudyflow:test` этим прогоном не останавливали. MySQL и Postgres не проверялись.

При старте сервер по-прежнему читает `waiting` и не создаёт для них задачу. Тот же вызов `ExpireWaiting` и `CloseLostAgents` делает `cmd/server/setup.go`. Обычный сегмент без manual-границы при протухшем lease возвращается в очередь, как раньше, и не становится `success`. Если попытка после manual-границы уже записала старт команд, сегмент становится `error` с причиной `agent_lost`. Текст ошибки говорит, что команда могла завершиться на агенте. Задача этой попытки из очереди снимается. Следующий запуск — `retry` с новым номером. Повторный play после успеха остаётся 409 и второй попытки не создаёт.

Прогон в контейнере `golang:1.27`:

```text
CGO_ENABLED=0 go test -count=1 ./server/pipeline/ -run TestRerunExpired
CGO_ENABLED=1 go test -tags sqlite -count=1 ./server/queue/
CGO_ENABLED=1 go test -tags "test sqlite" -count=1 ./server/api/ -run "TestSegmentRestart|TestSegmentPlay"
CGO_ENABLED=0 go test -tags external_web -count=1 -run "^$" ./cmd/server/
```

Все четыре команды прошли 2026-12-01. `cmd/server` собран без тестов: каталога `web/dist` нет.

### F1. Локальный вход

Статус: Tested на sqlite. MySQL и Postgres не проверялись. Страницу входа в браузере не открывали: запущенный образ этого интерфейса не содержит.

Вход не требует forge. `WOODPECKER_BOOTSTRAP_TOKEN` — одноразовый секрет установки, не пароль. Пока администратора нет и секрет задан, `GET /api/setup` говорит, что форму можно показать. Без секрета форма создания администратора не предлагается. После первого администратора `POST /api/setup` отвечает 409. `POST /api/setup/recover` меняет пароль уже существующего администратора и второго пользователя не создаёт. Совпадение email не связывает учётную запись forge. Пять неверных паролей запирают вход на 15 минут. Отключённый пользователь не получает сессию. Личный токен показывается один раз, отзывается и сам по себе не делает пользователя администратором.

Перед миграцией `036` `add-local-login` скопируйте файл sqlite или снимите dump. Откат — вернуть эту копию. Миграция добавляет колонки пароля и таблицу `personal_tokens`. Строки пользователей и OAuth-токены она не переписывает.

Прогон в контейнере `golang:1.27` 2026-12-01:

```text
CGO_ENABLED=0 go test -count=1 ./server/services/identity/
CGO_ENABLED=1 go test -tags "test sqlite" -count=1 ./server/api/ -run TestLocalLogin
CGO_ENABLED=1 go test -tags sqlite -count=1 ./server/store/datastore/migration/ -run TestAddLocalLogin
CGO_ENABLED=0 go test -tags external_web -count=1 -run "^$" ./cmd/server/
```

Команды прошли. Отдельная техническая учётная запись со scope в этот срез не входила.

### F2. Несколько подключений forge

Статус: Tested на sqlite. MySQL и Postgres не проверялись. Живой Gitea или Forgejo не поднимался. Страницу подключений в браузере не открывали.

Один инстанс хранит несколько записей forge. Репозитории с одним именем на разных подключениях остаются двумя строками: ключ по-прежнему `(forge_id, forge_remote_id)`. Для Gitea и Forgejo способ доступа — уже существующий oauth. Секрет клиента в ответ списка не входит. Проверка TLS включена, пока администратор сам не поставит `skip_verify`. `POST /api/forges/{id}/test` ходит на `/api/v1/version` этого адреса и не отправляет секрет. Повтор доставки с тем же `X-Gitea-Delivery` или `X-Forgejo-Delivery` не создаёт второй pipeline. История доставки не хранит секрет и заголовок подписи. Событие чужого forge не принимается за событие этого подключения.

Перед миграцией `037` `add-forge-connections` скопируйте файл sqlite или снимите dump. Откат — вернуть эту копию. Миграция добавляет колонки статуса и таблицу `webhook_deliveries`. Секреты forge она не переписывает.

Импорт репозитория по-прежнему идёт от имени пользователя этого forge и записывает его `forge_id`. Отдельного импорта без токена пользователя нет.

### F3. Регистрация агента

Статус: Tested на sqlite для миграции и без базы для auth, фильтра и HTTP. MySQL и Postgres не проверялись. Живой агент не подключался. Страницу агентов в браузере не открывали.

Создание агента возвращает одноразовый enrollment и команду `woodpecker-agent` с реальными флагами `WOODPECKER_SERVER`, `WOODPECKER_AGENT_SECRET` и, если выбран, `WOODPECKER_BACKEND`. Опубликованного образа нет: текст указывает на `docker/Dockerfile.agent.multiarch`. Обычный GET агента секрет не возвращает. Повторное предъявление того же enrollment с новым id не создаёт второго агента. После первого входа агент продолжает пользоваться собственным токеном.

Pause и drain ставят `no_schedule` и снимают агента с ожидания новой задачи. Уже взятую задачу они не отменяют. Revoke очищает токен и отклоняет следующий heartbeat. Агент без scope берёт задачи как раньше. Агент с `repo_id` не берёт задачу другого проекта. Отдельной причины ожидания, которой нет в очереди, API не добавляет: очередь по-прежнему отдаёт `waiting_on_deps`.

Перед миграцией `038` `add-runner-enrollment` скопируйте файл sqlite или снимите dump. Откат — вернуть эту копию. Миграция добавляет колонки агента и не переписывает существующие токены.

Прогон в контейнере `golang:1.27` 2026-12-01:

```text
CGO_ENABLED=0 go test -count=1 ./server/model/ ./server/forge/ ./server/scheduler/ ./server/rpc/ -run "TestAgent_|TestProbe|TestVersion|TestProject|TestAuth|TestGetAgent"
CGO_ENABLED=1 go test -tags "test sqlite" -count=1 ./server/api/ -run "TestPostAgent|TestPostOrgAgent|TestPostForge|TestPatchForge|TestHook|TestRunner|TestGetAgent|TestAgentPause"
CGO_ENABLED=1 go test -tags sqlite -count=1 ./server/store/datastore/ -run TestTwoForges
CGO_ENABLED=1 go test -tags sqlite -count=1 ./server/store/datastore/migration/ -run "TestAddForge|TestAddRunner"
CGO_ENABLED=0 go test -tags external_web -count=1 -run "^$" ./cmd/server/
```

Команды прошли. `vue-tsc --noEmit -p tsconfig.json` из каталога `web` тоже прошёл.

### F4. Токены, оболочка и темы

Статус: Tested для выбора пунктов навигации и для смены темы на странице входа. Оболочку под вошедшим пользователем, обзор, проекты, пайплайны, раннеров и интеграции в браузере не открывали: dev-сервер Vite без сессии и без API. Образ `cloudyflow:test` не пересобирался.

Светлая и тёмная темы заданы отдельными значениями `--wp-*` в `web/src/style.css`. Активный пункт меню берёт `--wp-nav-active` и `--wp-nav-active-text`, без класса `dark:` поверх одного фиолетового. Отступ и шрифт оболочки — токены `--spacing-shell`, `--text-shell` и `--font-shell` в существующем `@theme`. Выбор `auto`, `light` или `dark` пишется в `cloudyflow:theme`. Если этого ключа ещё нет, читается прежний `woodpecker:theme`.

Боковая панель делится на рабочее место и администрирование. У обычного пользователя видны обзор, репозитории, пайплайны, секреты и настройки. Раннеры этого пользователя появляются только когда сервер разрешил `WOODPECKER_USER_REGISTERED_AGENTS`. У администратора раннеры, интеграции, очередь и администрирование лежат во второй группе. Environments, artifacts и analytics не добавлены. Design preview не включался: это пакет F5.

Страница пайплайна не перерисовывалась. На ней остаются прежние workflow, step и рёбра `depends_on`. Новых стрелок и пустых вкладок нет.

Прогон 2026-12-01 из каталога `web`:

```text
.\node_modules\.bin\vitest.cmd --run src/components/layout/shell/shellNav.test.ts src/lib/pipelineGraph.test.ts src/components/repo/pipeline/PipelineGraph.test.ts
.\node_modules\.bin\vue-tsc.cmd --noEmit --pretty false -p tsconfig.json
```

Обе команды прошли: 19 тестов, `vue-tsc` без ошибок. Страница входа на `http://127.0.0.1:8010/login` открыта. `light` даёт белую карточку и `data-theme=light`, `dark` даёт карточку `rgb(36, 37, 38)` и `data-theme=dark`. Оба значения записались в `cloudyflow:theme`.

### F5. Реестр и просмотр макета

Статус: Tested для каталога, отказа включить planned и прямого URL выключенного preview. Экран реестра и включённый preview в браузере под сессией не открывались: dev-сервер без входа и без API. MySQL и Postgres не проверялись. Новой миграции нет: флаг пишется в уже существующую `server_configs`.

Реестр — список в коде. У записи есть ключ, статус и отдельный признак включённости. `design_preview` по умолчанию выключен, администратор может его включить. `environments`, `artifacts` и `analytics` имеют статус `planned`: запись `true` в конфиге их не включает, `PATCH` отвечает 409 и ничего не сохраняет. Стабильные вход, подключения Git и регистрация раннера не выключаются этим реестром.

`GET /api/features/:key/use` для выключенной возможности отвечает 403, даже если адрес известен заранее. Для включённого preview ответ только `{"mode":"fixture"}`. Страница после этого показывает подписи образцов и не вызывает API окружений, артефактов или аналитики. Пока preview выключен, пункта в боковой панели нет. Без сессии `/admin/preview` уходит на вход и образцы не рисует.

Прогон в контейнере `golang:1.27` 2026-12-01:

```text
CGO_ENABLED=0 go test -count=1 ./server/model/ -run "TestDesignPreview|TestPlannedFeature|TestStableLogin"
CGO_ENABLED=1 go test -tags "test sqlite" -count=1 ./server/api/ -run "TestFeatureList|TestPlannedFeature|TestDisabledPreview|TestEnabledPreview|TestEnablingPreview"
CGO_ENABLED=0 go test -tags external_web -count=1 -run "^$" ./cmd/server/
```

Команды прошли. Из каталога `web`: Vitest `shellNav.test.ts`, `features.test.ts` и тесты графа — 23 теста; `vue-tsc --noEmit` прошёл. Прямой адрес `http://127.0.0.1:8010/admin/preview` без сессии открыл вход, текста образцов на странице не было.

### Документы

Эта папка `project/` — источник правды. В ней требования, план пакетов, нарезка сегментов, API и миграции с 034, разбор пяти эталонных снимков в `project/screenshots/`, ограничения и двадцать сценариев приёмки. Короткие файлы в корне и `docs/architecture/` указывают сюда. Пример ожидания — `project/examples/approval.yaml`. Ключ `artifacts` парсер ещё не принимает.

## Не сделано

Локальный вход, несколько подключений forge, регистрация агента, токены, оболочка и реестр возможностей есть. Дальше по фундаменту — сборка образов, backup и проверка сценариев, пакет F6. Кнопка play и skip для ожидающего сегмента есть на странице пайплайна. Записи audit копятся, экрана ещё нет.

Всё, что в [03-capability-matrix.md](03-capability-matrix.md) помечено «Нет». В интерфейсе сознательно отсутствуют:

- счётчик артефактов
- вкладки окружений, если сущности нет
- пункты Issues, Wiki, Packages, Releases, Monitoring из макетов
- графики success rate и P95
- поиск по всей инсталляции

## Известные ограничения среза

- Колонка графа называется «Этап N», потому что stage в базе нет.
- Рёбра между карточками рисуются по `depends_on`. Подсветка выбранного шага и шкала времени есть. Виртуализация очень большого лога всё ещё не сделана.
- Обзор не обновляется сам, пока ленту не перезагрузят. SSE на обзор ещё не подключён.
- `go` нет в системном `PATH`. Сегменты, компилятор и модель прогнаны Go 1.27.0 из `%LOCALAPPDATA%\go-sdk`. Тест миграции 034 на sqlite прогнан в контейнере `golang:1.27` с `CGO_ENABLED=1`. MySQL и Postgres не проверялись.
- Docker-образ сервера не собирался: Dockerfile ждёт готовый бинарник.

## Как обновлять этот файл

После пакета дописать секцию: статус, файлы, команды, вывод, что осталось дырой. Не стирать историю прогнанных команд.

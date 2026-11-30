# Статус форка

Дата среза: 2026-11-30. База: `f268900b824309eafc5af0a7911987697080d0f1`.

Язык пайплайна с этого среза — CloudyFlow, не диалект Woodpecker. Правила: [11-pipeline-language.md](11-pipeline-language.md).

## Язык файла, после отказа от совместимости

Статус разбора: ключи `needs` и `approval` принимаются. Ключи `depends_on` и `manual` в файле отклоняются, а не игнорируются. Исполнение play по-прежнему не сделано, поэтому lint без флага исполнения и компилятор по-прежнему не дают такому шагу уйти в обычный контейнер. Архив workspace между сегментами записывается отдельно, см. пакет P2.5.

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

### Документы

Эта папка `project/` — источник правды. В ней требования, план пакетов, нарезка сегментов, API и миграции с 034, разбор пяти эталонных снимков в `project/screenshots/`, ограничения и двадцать сценариев приёмки. Короткие файлы в корне и `docs/architecture/` указывают сюда. Примеры YAML с `manual` и `artifacts` в `project/examples/` не лежат: manual разбирается, но не исполняется, а `artifacts` парсер ещё не принимает.

## Не сделано

Следующие пакеты по критическому пути: P2.6 play/skip и идемпотентность, P2.7 кнопка в интерфейсе, P2.8 рестарт с уже начатым сегментом и потеря агента. Пока нет play, шаг после manual-границы в очередь не ставится. Дальше по плану UI-3, UI-4 и фазы P3–P6: артефакты, кеш, окружения, RBAC, audit. Артефакты берут тот же `server/services/storage`.

Всё, что в [03-capability-matrix.md](03-capability-matrix.md) помечено «Нет». В интерфейсе сознательно отсутствуют:

- кнопка запуска manual job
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

# Статус реализации

Актуальный статус и журнал прогонов: [`project/04-status.md`](project/04-status.md). План и приёмка: [`project/README.md`](project/README.md).

База: Woodpecker CI v3, коммит `f268900b824309eafc5af0a7911987697080d0f1`. Статус `Tested` ставится только после прогона указанных команд в этом окружении.

| Возможность | Статус | Где смотреть |
|---|---|---|
| Сборка и модель upstream (pipeline / workflow / step, DAG `depends_on`, очередь в памяти, SQLite/MySQL/Postgres, gRPC агент, SSE логов) | Уже было в базе | `server/model`, `server/queue`, `pipeline/frontend/yaml` |
| Оболочка CloudyFlow: боковая панель, обзор, список пайплайнов | Implemented | `web/src/components/layout/shell/WorkspaceShell.vue`, `web/src/views/Overview.vue` |
| Граф пайплайна по реальным step и `depends_on`, рёбра между карточками, шкала по `started`/`finished` | Tested | `web/src/lib/pipelineGraph.ts`, `PipelineGraph.vue` |
| Поиск по журналу и повтор строки SSE без дубля | Tested | `web/src/lib/logSearch.ts`, `PipelineLog.vue` |
| Нарезка workflow на сегменты до manual-границы | Tested | `pipeline/frontend/yaml/segments`. Очередь использует нарезку с пакета P2.4 |
| Таблица jobs с фильтром и поиском по уже загруженным step | Implemented | `PipelineJobsTable.vue` |
| Просмотр логов выбранного step | Уже было, встроено в новую страницу | `PipelineLog.vue` |
| Restart, cancel, approve/decline protected pipeline | Уже было | `PipelineWrapper.vue`, `Pipeline.vue` |
| Старый список шагов | Сохранён переключателем «Список шагов» | `Pipeline.vue` |
| Разбор `approval` и `needs`, отказ от ключей `manual` и `depends_on` в файле | Tested | `pipeline/frontend/yaml`. В JSON записи поле по-прежнему `depends_on` |
| Очередь режет workflow на границе manual | Tested | `server/pipeline/queue.go`. Без manual одна задача, как раньше |
| Play, skip, cancel, retry и timeout ожидания | Tested | `server/api/segment.go`, `server/pipeline/play.go`. Sqlite, `go test -tags "test sqlite"` |
| Запись audit для play, skip, cancel, retry, timeout и отказа protected | Tested | миграция `035` `add-audit-events`. Экрана нет |
| Кнопка play и skip ожидающего сегмента | Tested | `web/src/components/repo/pipeline/PipelineWaiting.vue`. Диалог inputs, secret как password |
| Рестарт `waiting` и потеря агента после начатых команд | Tested | `server/pipeline/agent_lost.go`. Sqlite `TestSegmentRestartAndLostAgent`. MySQL и Postgres не проверялись. Живой процесс не перезапускали |
| Архив workspace между сегментами | Tested | `server/services/storage`, `pipeline/workspace`. Общий каталог `WOODPECKER_STORAGE_PATH`. Docker и Kubernetes каталог не отдают и такой сегмент завершают ошибкой |
| Таблицы сегментов и восстановление `waiting` без повторной постановки в очередь | Tested | миграция `034` `add-workflow-segments`. Sqlite в контейнере с CGO. MySQL и Postgres не проверялись |
| Артефакты, кеш, environments, RBAC, audit | Not started | `KNOWN_LIMITATIONS.md` |
| Локальный вход, bootstrap, блокировка и личный токен | Tested | `server/api/local_auth.go`, миграция `036`. Sqlite. MySQL и Postgres не проверялись. Страницу входа в браузере не открывали |
| Несколько подключений Gitea и Forgejo, история webhook | Tested | миграция `037`. Sqlite. Живой forge не поднимался. Секрет в список и в историю не входит |
| Регистрация агента, pause, drain, revoke, scope проекта | Tested | миграция `038`, `server/api/runner.go`. Живой агент не подключался. GET секрет не возвращает |
| Токены, темы и навигация оболочки | Tested | `web/src/style.css`, `shellNav.ts`. Vitest и `vue-tsc` прошли. Тема проверена на странице входа. Оболочку под сессией в браузере не открывали |
| Реестр возможностей и design preview | Tested | `server/model/feature.go`, `server/api/feature.go`. Planned не включается. Выключенный preview отвечает 403. Экран под сессией не открывали |
| Счётчики на обзоре | Implemented, только по ленте `GET` pipeline feed | не all-time аналитика |

## Проверки этого среза

Выполнены в `web/` на Node 24.19.0, pnpm 12.23.0:

- `pnpm typecheck` — успешно.
- `pnpm lint` при `CI=true` — успешно, без предупреждений.
- `pnpm format:check` — успешно.
- `pnpm test` — 14 файлов, 110 тестов, все прошли. В том числе `src/lib/pipelineGraph.test.ts` и `src/components/repo/pipeline/PipelineGraph.test.ts`.
- `pnpm build` — production-сборка Vite собралась.

Более поздний прогон фронтенда — 15 файлов, 123 теста, см. [`project/04-status.md`](project/04-status.md).

Go 1.27.0 лежит в `%LOCALAPPDATA%\go-sdk`, не в системном `PATH`. Прогнаны сборщик, компилятор, lint, сегменты, `server/pipeline`, модель, RPC и очередь, кроме sqlite-снимка без CGO. MySQL и Postgres не проверялись. Образ сервера не собирался: Dockerfile копирует уже собранный бинарник.

Страница пайплайна в браузере не открывалась: для неё нужен запущенный сервер и вход через forge. Поведение графа проверено тестом компонента: два step раскладываются в «Stage 1» и «Stage 2», клик по `tofu plan` шлёт `select` с pid `2`.

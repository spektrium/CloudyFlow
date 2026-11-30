# Статус реализации

Актуальный статус и журнал прогонов: [`project/04-status.md`](project/04-status.md). План и приёмка: [`project/README.md`](project/README.md).

База: Woodpecker CI v3, коммит `f268900b824309eafc5af0a7911987697080d0f1`. Статус `Tested` ставится только после прогона указанных команд в этом окружении.

| Возможность | Статус | Где смотреть |
|---|---|---|
| Сборка и модель upstream (pipeline / workflow / step, DAG `depends_on`, очередь в памяти, SQLite/MySQL/Postgres, gRPC агент, SSE логов) | Уже было в базе | `server/model`, `server/queue`, `pipeline/frontend/yaml` |
| Оболочка CloudyFlow: боковая панель, обзор, список пайплайнов | Implemented | `web/src/components/layout/shell/WorkspaceShell.vue`, `web/src/views/Overview.vue` |
| Граф пайплайна по реальным step и `depends_on`, рёбра между карточками, шкала по `started`/`finished` | Tested | `web/src/lib/pipelineGraph.ts`, `PipelineGraph.vue` |
| Поиск по журналу и повтор строки SSE без дубля | Tested | `web/src/lib/logSearch.ts`, `PipelineLog.vue` |
| Нарезка workflow на сегменты до manual-границы | Tested | `pipeline/frontend/yaml/segments`. Парсер YAML и очередь не менялись |
| Таблица jobs с фильтром и поиском по уже загруженным step | Implemented | `PipelineJobsTable.vue` |
| Просмотр логов выбранного step | Уже было, встроено в новую страницу | `PipelineLog.vue` |
| Restart, cancel, approve/decline protected pipeline | Уже было | `PipelineWrapper.vue`, `Pipeline.vue` |
| Старый список шагов | Сохранён переключателем «Список шагов» | `Pipeline.vue` |
| Разбор `manual` и `inputs`, отказ запускать их как обычный шаг | Tested | `pipeline/frontend/yaml/types/manual.go`, lint и compiler. Очередь сегментов ещё не режет задачу |
| Таблицы сегментов и восстановление `waiting` без повторной постановки в очередь | Tested | миграция `034` `add-workflow-segments`. Sqlite в контейнере с CGO. MySQL и Postgres не проверялись |
| Артефакты, кеш, environments, RBAC, audit | Not started | `KNOWN_LIMITATIONS.md` |
| Счётчики на обзоре | Implemented, только по ленте `GET` pipeline feed | не all-time аналитика |

## Проверки этого среза

Выполнены в `web/` на Node 24.19.0, pnpm 12.23.0:

- `pnpm typecheck` — успешно.
- `pnpm lint` при `CI=true` — успешно, без предупреждений.
- `pnpm format:check` — успешно.
- `pnpm test` — 14 файлов, 110 тестов, все прошли. В том числе `src/lib/pipelineGraph.test.ts` и `src/components/repo/pipeline/PipelineGraph.test.ts`.
- `pnpm build` — production-сборка Vite собралась.

Go на этой машине нет, поэтому пакеты `server/` и `pipeline/` здесь не гонялись. Образ сервера в `docker/Dockerfile.server.multiarch.rootless` копирует уже собранный бинарник из `dist/` и сам код не компилирует. Docker 29.9.1 на хосте есть, но без `go build` образ с новым UI не из чего собирать.

Страница пайплайна в браузере не открывалась: для неё нужен запущенный сервер и вход через forge. Поведение графа проверено тестом компонента: два step раскладываются в «Stage 1» и «Stage 2», клик по `tofu plan` шлёт `select` с pid `2`.

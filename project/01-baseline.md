# База upstream

Факты сняты с дерева `f268900b824309eafc5af0a7911987697080d0f1`. Не опирайтесь на память о старом Woodpecker 2.x: это модуль `go.woodpecker-ci.org/woodpecker/v3`, Go 1.27, Vue 3.5, Vite 8, Tailwind 4, pnpm 12, Node >= 24.

## Процессы

Один сервер и один или несколько агентов.

| Процесс | Вход | Роль |
|---|---|---|
| `cmd/server` | HTTP Gin, gRPC | API, авторизация, компиляция, планировщик, очередь |
| `cmd/agent` | gRPC к серверу | Исполнение workflow в Docker, Kubernetes или local backend |
| `cmd/cli` | HTTP API | Управление с машины пользователя |
| `web` | статика, в проде встраивается в сервер | Интерфейс |

Браузер получает события и логи по SSE:

- `GET /api/stream/events` через `web/src/lib/api/index.ts` метод `on`
- `GET /api/stream/logs/:repoId/:pipeline/:step` метод `streamLogs`

Отдельный WebSocket ради нового интерфейса не заводим, пока SSE хватает. Расширять нужно существующий поток.

## Данные

Драйверы: `sqlite3`, `mysql`, `postgres` (`server/store/datastore/init_cgo.go`). Миграции — `xormigrate`, список в `server/store/datastore/migration/migration.go`. Последняя на этой базе — `033_add_agent_token_hash`. Следующая новая миграция форка начинается с `034`. Номер `024` в истории уже ломался (`031_drop-024-migration-artifact`): новые миграции только дописываются в конец `migrationTasks`.

Очередь: `server/queue`, backend ровно один — `memory`. Задачи можно дублировать в таблицу через `WithTaskStore`. Lease задачи настраивается, короче трёх интервалов renew агента значение отвергается.

## Модель выполнения

- `server/model/pipeline.go` — запуск на событие и commit.
- `server/model/workflow.go` — один workflow, поле `DependsOn []string`, `Children []*Step`.
- `server/model/step.go` — шаг. Типы: `clone`, `service`, `plugin`, `commands`, `cache`. Поле `DependsOn`.
- `server/model/const.go` — статусы и события.

События webhook: `push`, `pull_request`, `pull_request_closed`, `pull_request_metadata`, `tag`, `release`, `deployment`, `cron`, `manual`.

Статусы: `created`, `pending`, `running`, `success`, `failure`, `killed`, `canceled`, `error`, `skipped`, `blocked`, `declined`.

`blocked` и `declined` — подтверждение всего pipeline мейнтейнером (protected), не ручной шаг. API: `POST /api/repos/:repo_id/pipelines/:number/approve` и `.../decline`. Нужны права push.

`manual` как событие — ручной запуск pipeline. В модели pipeline есть `SelectedWorkflow`: можно запустить один workflow и его жёсткие зависимости. Это не пауза на step.

## Как YAML становится задачей

1. Разбор: `pipeline/frontend/yaml`.
2. Step описывается `pipeline/frontend/yaml/types/container.go`: `image`, `commands`, `depends_on`, `when`, `failure`, `environment`, `volumes`, `settings`, backend options. Поля `manual` нет.
3. Workflow: `pipeline/frontend/yaml/types/workflow.go` — `steps`, `services`, `depends_on`, `when`, `concurrency`, `labels`, `clone`, `skip_clone`.
4. Компилятор DAG: `pipeline/frontend/yaml/compiler/dag.go`. Если ни у одного шага нет `depends_on`, шаги идут строго по порядку, каждый в своём stage. Если зависимость указана хотя бы у одного, это DAG: пустой `depends_on` значит «стартовать сразу». Повтор имени и отсутствующая обязательная зависимость — ошибка компиляции. Необязательная зависимость пропускается.
5. `server/pipeline/items.go` собирает workflow в элемент планировщика.
6. `server/pipeline/queue.go` функция `pipelineTasks` кладёт **весь** workflow в одну `model.Task`: JSON `rpc.Workflow` с полным config и timeout репозитория. Зависимости между workflow становятся зависимостями задач очереди. Concurrency group, если задан, ограничивает параллельность workflow, не step.

Следствие: агент не умеет отпустить слот посередине workflow. Workspace общий только у шагов одного workflow. Между workflow файлы сами не переносятся. Документация upstream прямо говорит использовать storage-плагин.

## Уже существующие механизмы, которые нельзя писать заново

| Механизм | Где |
|---|---|
| Restart pipeline | `server/pipeline/restart.go`. Создаёт новый pipeline, `Parent` = номер старого, конфиг берётся из сохранённого и может быть заново запрошен у config extension. Restart статуса `blocked` запрещён |
| Cancel | `server/pipeline/cancel.go`, API `POST .../cancel` |
| Удаление pipeline | `DELETE /api/repos/:repo_id/pipelines/:number`, только admin репозитория |
| Cron | `server/cron`, API `/api/repos/:repo_id/cron`, поля name, schedule, branch |
| Секреты | user, org, repo, global. Значение не возвращается после записи. Шифрование: `server/services/encryption` |
| Реестры образов | аналогично секретам, уровни user, org, repo, global |
| Агенты | `server/model/agent.go`, API `/api/agents` для admin, org-агенты, user-агенты если не выключена регистрация |
| Очередь admin | `GET /api/queue/info`, pause, resume |
| Лента | `GET /api/user/feed` |
| Логи | таблица log entries, чтение, скачивание, удаление. SSE дописывает строки |
| Фильтры pipeline | `PipelineFilter`: before, after, branch, events, ref, status. Пагинация списков есть |
| Условия `when` | события, ветки, статус предыдущих шагов через `runs_on` / `when.status` |
| `failure: ignore`, `fail`, `cancel` | `server/model/step.go` |
| Matrix | `pipeline/frontend/yaml/matrix` |
| Forge | GitHub, GitLab, Gitea, Forgejo, Bitbucket, Bitbucket Datacenter, addon |
| Права репозитория | `server/model/perm.go`: `pull`, `push`, `admin`. Org: member, admin. Инстанс: `user.admin` |
| Метрики | Prometheus client уже в `go.mod` |
| Health | `GET /healthz`, `GET /api/healthz` |
| OpenAPI | swaggo, генерация в `cmd/server/openapi` |

## Фронтенд на момент базы

Маршруты: `web/src/router.ts`. Главная раньше редиректила на репозитории. Список репозиториев, страница репозитория, pipeline (`Pipeline.vue` + логи + список шагов), настройки репозитория, org, admin (агенты, очередь, секреты, пользователи, forges), пользователь.

Стек нельзя менять без причины: Vue 3, Pinia, vue-router 5, vue-i18n 11, Tailwind 4, Vitest.

Тема была зелёной. Форк сменил акцент на фиолетовый в `web/src/tailwind.css` и тёмную primary-палитру в `web/src/style.css`.

## Что база не содержит

Отдельных таблиц environments, deployments, artifacts, approvals, audit, resource locks, secret providers, RBAC из шести ролей, include из другого репозитория, typed inputs, manual step. Поле `Pipeline.DeployTo` и событие `deployment` — это запуск деплоя как pipeline, не учёт окружения.

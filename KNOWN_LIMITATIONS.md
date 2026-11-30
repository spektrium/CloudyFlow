# Известные ограничения

Подробная модель ограничений, секретов и сегментов: [`project/09-security-and-constraints.md`](project/09-security-and-constraints.md) и [`project/06-execution-and-state.md`](project/06-execution-and-state.md). Источник правды — [`project/README.md`](project/README.md).

Это ограничения текущей базы и этого среза, а не будущие обещания.

## Выполнение

- Агент выполняет workflow целиком. Step внутри workflow делят один workspace и не ставятся в очередь по отдельности.
- YAML `manual` и `inputs` разбираются, но lint и компилятор отклоняют запуск, пока очередь не режет workflow на сегменты. Таблицы сегментов есть, строки `waiting` после рестарта читаются и в очередь не кладутся. Delayed и scheduled step по-прежнему не разбираются. Событие `manual` в Woodpecker — это ручной запуск всего пайплайна или выбранного workflow, а не пауза на step.
- `blocked` / `declined` относятся к protected pipeline (подтверждение мейнтейнера), а не к manual job.
- Restart создаёт новый pipeline с `parent` и может заново запросить конфиг у config extension. История старого pipeline не перезаписывается.
- Очередь — in-memory (`server/queue`, backend `memory`) с опциональным снимком задач в БД. Отдельных Redis/Kafka нет и не требуется для базовой установки.
- Exactly-once для произвольных команд агент не гарантирует. У upstream есть lease задачи.

## Интерфейс

- Колонка графа подписана «Этап N», потому что в модели нет stage. Если в колонке один workflow и workflow несколько, колонка называется именем workflow.
- В графе нет кнопок запуска manual job: такого API нет.
- Карточки артефактов, окружений и «Run manual jobs» не рисуются, чтобы не показывать нули и действия, которых сервер не выполняет.
- Обзор считает active, failed и blocked только по недавней ленте. Это не success rate и не P95.
- Глобальный поиск из макетов не сделан: отдельного поискового API нет.
- Пункты Issues, Wiki, Packages, Releases из макетов не добавлены: в Woodpecker их нет.
- `Navbar.vue` больше не монтируется. Файл оставлен, чтобы не терять upstream-разметку при синхронизации.

## Данные и доступ

- Права репозитория — `pull` / `push` / `admin`, плюс админ инстанса. Ролей Maintainer, Developer, Operator, Viewer нет.
- Секреты есть на уровне пользователя, организации и репозитория. Внешних provider-ов Vault/Infisical нет.
- Файлы между workflow сами не передаются. Для этого upstream предлагает storage-плагины.

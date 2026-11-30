# Состояния

Лицензия: CC-BY-SA-4.0, как и остальной каталог `docs/`.

Соответствие статусам Woodpecker и состояния сегмента: [`project/06-execution-and-state.md`](../../project/06-execution-and-state.md).

Woodpecker хранит один набор статусов для pipeline, workflow и step (`server/model/const.go`):

| Статус | Смысл |
|---|---|
| `created` | внутренняя заготовка |
| `pending` | можно выполнять, в том числе пока задача в очереди |
| `running` | агент выполняет |
| `success` | код выхода 0 |
| `failure` | ненулевой код |
| `killed` | отменено во время выполнения |
| `canceled` | отменено до старта |
| `error` | ошибка конфигурации или системы |
| `skipped` | условие или зависимость не пустили задачу |
| `blocked` | pipeline ждёт подтверждения мейнтейнера |
| `declined` | подтверждение отклонено |

Отдельных статусов `queued`, `manual`, `waiting_approval`, `waiting_resource`, `timed_out`, `retrying` в базе нет.

- Ожидание очереди и resource/concurrency group остаётся `pending`. Причина видна в задаче очереди, не в статусе step.
- `blocked` — ближайший аналог waiting approval, но только для всего pipeline.
- Истечение lease задачи возвращает её в очередь (`ErrTaskExpired`), отдельного `timed_out` у step нет.
- Retry — это новый pipeline. Старого статуса `retrying` нет.

Переходы, которые сервер уже запрещает: restart pipeline в статусе `blocked`. Двойной запуск той же queue task удерживается идентификатором задачи и lease. Новые состояния имеет смысл добавлять только вместе с сегментами выполнения из ADR 0002, иначе UI и агент разъедутся.

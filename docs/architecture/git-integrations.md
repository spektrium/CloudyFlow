# Git-подключения. План

Адаптеры Gitea, Forgejo, GitHub, GitLab и Bitbucket уже есть в `server/forge`. Основной forge задаётся окружением. Репозиторий хранит пару `forge_id` и внешний id.

Несколько подключений из интерфейса, мастер и история webhook ещё не сделаны. Их добавляют к таблице `forges`, без второго реестра. Порядок — пакет F2 в [`project/12-platform-foundation.md`](../../project/12-platform-foundation.md).

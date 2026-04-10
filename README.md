# Workstation Agent

Linux-демон на Go для pull-based управления конфигурацией рабочих мест через Control Plane API и локальный запуск `ansible-playbook`.

## Что реализовано

- регистрация агента
- heartbeat
- получение desired state
- кэширование и загрузка playbook artifacts
- локальное JSON state
- reconcile только по изменившимся ресурсам
- inventory upload
- execution runs и execution events
- пример `systemd` unit

## Структура

```text
cmd/agent
internal/app
internal/api
internal/config
internal/inventory
internal/logging
internal/model
internal/playbooks
internal/reconcile
internal/registration
internal/runner
internal/state
configs/config.example.yaml
packaging/workstation-agent.service
```

## Запуск

1. Скопировать `configs/config.example.yaml` в `/etc/workstation-agent/config.yaml`.
2. Указать `server.base_url` и `auth.registration_token`.
3. Убедиться, что на хосте установлен `ansible-playbook`.
4. Собрать бинарник: `go build ./cmd/agent`
5. Запустить: `./agent -config ./configs/config.example.yaml`

## Ограничения MVP

- фактический агентский API взят из Swagger на `127.0.0.1:8000/openapi.json`
- YAML-парсер поддерживает простой конфиг из примера
- ожидается `.tar.gz` артефакт с `playbook.yml` внутри
- неизвестные типы ресурсов игнорируются без падения процесса

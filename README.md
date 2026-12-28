# Mykola Hub

Панель для домашнього сервера на Raspberry Pi: метрики, UPS, торенти, процеси, VPN, сповіщення й керування живленням. Працює як PWA на iPhone, вхід через Face ID (passkey). Telegram-бот і Mini App лишаються запасним варіантом.

## Як влаштовано

- `cmd/mykola-miniapp`: запуск і команди `setup-code`, `hook-token`
- `internal/httpapi`: маршрути, доступ, заголовки безпеки
- `internal/auth`, `internal/store`: passkeys, сесії, SQLite
- `internal/push`: сповіщення з чергою, яка переживає перезапуск
- `internal/metrics`, `ups`, `system`, `processes`, `qbittorrent`: дані для сторінок
- `frontend`: Vue 3, збірка вбудовується в Go-програму
- `server`: скрипти, служби systemd і правило polkit, див. [server/README.md](server/README.md)

Застосунок працює без прав root. Дані, які може прочитати лише root, раз на хвилину готує `mykola-hoststats`.

## Встановлення

Потрібні Go, Node 20 і компілятор C (для SQLite).

```bash
cp config.example.toml config.toml && chmod 600 config.toml
make build
make server-install
sudo systemctl enable --now mykola-miniapp
```

Перший пристрій: `./bin/mykola-miniapp setup-code`, потім на сторінці входу «Додати цей пристрій».

## Розробка

```bash
make dev    # сторінка на http://127.0.0.1:5173, дані з працюючої служби
make check  # усі перевірки, ті самі, що в CI
```

Для `make dev` тимчасово постав `allow_dev_bypass = true` у `config.toml` і перезапусти службу. Це відкриває перегляд лише для прямих запитів із самої машини; живлення, завершення процесів і видалення торентів усе одно потребують Face ID.

Оновлення на сервері: `make deploy`.

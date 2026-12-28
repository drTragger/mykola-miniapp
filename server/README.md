# Скрипти сервера

Працюють на Raspberry Pi окремо від miniapp і надсилають сповіщення в PWA через `/api/hooks/...`.

| Скрипт | Що робить |
|---|---|
| `mykola-upswatch.sh` | Стежить за UPS, вимикає Raspberry Pi при критичному заряді |
| `mykola-ups-powercut.sh` | Знеструмлює UPS після вимкнення, якщо це замовив `upswatch` |
| `mykola-tempwatch.sh` | Попереджає про перегрів, вимикає Raspberry Pi від 85 °C |
| `mykola-datawatch.sh` | Повертає диск `/data`, якщо він відпав від USB |
| `mykola-hoststats.sh` | Щохвилини читає температуру `/data` і стан VPN для miniapp, яка працює без прав root |
| `mykola-backup` | Щоночі робить бекап на `/data` і зашифровану копію на флешку |

UUID дисків у `mykola-datawatch.sh` і `mykola-backup` прив'язані до конкретного сервера.

## Встановлення

```bash
make server-install
```

Команда оновлює скрипти, служби systemd (разом із `mykola-miniapp.service`) і правило polkit, вмикає `mykola-hoststats.timer` та перезапускає `mykola-upswatch`. Файлів нижче вона не чіпає. Зміни у службі miniapp почнуть діяти після `make restart`.

Правило `polkit/50-mykola-power.rules` дозволяє користувачу `mykola` вимикати й перезавантажувати сервер без sudo. Служба miniapp пише лише у `storage/` і не може використати sudo.

## Файли, яких немає в git

| Файл | Вміст |
|---|---|
| `/etc/mykola-upswatch.conf` | Пороги UPS і токен Telegram, зразок у `mykola-upswatch.conf.example` |
| `/etc/mykola-pwa.header` | `Authorization: Bearer <токен>`, токен дає `mykola-miniapp hook-token` |
| `/etc/mykola-backup.pass` | Пароль від копій на флешці |

Усі три мають належати root і мати права `600`.

Новий токен бота: `sudo server/set-telegram-token`. Скрипт перевірить його, запише в обидва файли й перезапустить служби.

На новому сервері після встановлення увімкни служби:

```bash
sudo systemctl enable --now mykola-upswatch mykola-ups-powercut mykola-tempwatch.timer mykola-datawatch.timer mykola-hoststats.timer mykola-backup.timer mykola-miniapp
```

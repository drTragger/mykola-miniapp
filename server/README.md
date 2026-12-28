# Скрипти сервера

Працюють на Raspberry Pi окремо від miniapp і надсилають сповіщення в PWA через `/api/hooks/...`.

| Скрипт | Що робить |
|---|---|
| `mykola-upswatch.sh` | Стежить за UPS, вимикає Raspberry Pi при критичному заряді |
| `mykola-ups-powercut.sh` | Знеструмлює UPS після вимкнення, якщо це замовив `upswatch` |
| `mykola-tempwatch.sh` | Попереджає про перегрів, вимикає Raspberry Pi від 85 °C |
| `mykola-datawatch.sh` | Повертає диск `/data`, якщо він відпав від USB |
| `mykola-backup` | Щоночі робить бекап на `/data` і зашифровану копію на флешку |

UUID дисків у `mykola-datawatch.sh` і `mykola-backup` прив'язані до конкретного сервера.

## Встановлення

```bash
make server-install
```

Команда оновлює скрипти й служби systemd та перезапускає `mykola-upswatch`. Файлів нижче вона не чіпає.

## Файли, яких немає в git

| Файл | Вміст |
|---|---|
| `/etc/mykola-upswatch.conf` | Пороги UPS і токен Telegram, зразок у `mykola-upswatch.conf.example` |
| `/etc/mykola-pwa.header` | `Authorization: Bearer <токен>`, токен дає `mykola-miniapp hook-token` |
| `/etc/mykola-backup.pass` | Пароль від копій на флешці |

Усі три мають належати root і мати права `600`.

На новому сервері після встановлення увімкни служби:

```bash
sudo systemctl enable --now mykola-upswatch mykola-ups-powercut mykola-tempwatch.timer mykola-datawatch.timer mykola-backup.timer
```

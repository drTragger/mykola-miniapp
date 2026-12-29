# Скрипти сервера

Працюють на Raspberry Pi окремо від miniapp і надсилають сповіщення в PWA через `/api/hooks/...`.

| Скрипт | Що робить |
|---|---|
| `mykola-upswatch` | Стежить за UPS, вимикає Raspberry Pi при критичному заряді |
| `mykola-ups-powercut` | Знеструмлює UPS після вимкнення, якщо це замовив `upswatch` |
| `mykola-tempwatch` | Попереджає про перегрів, вимикає Raspberry Pi від 85 °C |
| `mykola-data-mount-watch` | Повертає диск `/data`, якщо він відпав від USB. Якщо диск завис або від'єднаний, один раз просить перепідключити його й чекає |
| `mykola-hoststats` | Щохвилини читає температуру `/data` і стан VPN для miniapp, яка працює без прав root |
| `mykola-disk-health` | Щогодини порівнює показники SMART обох дисків і повідомляє, якщо помилок побільшало |
| `mykola-vpn-port` | Щохвилини подовжує порт Proton VPN і ставить той самий порт у qBittorrent |
| `mykola-vpn-routing` | Спрямовує qBittorrent, Prowlarr, Radarr і Sonarr через VPN |
| `mykola-backup` | Щоночі робить бекап на `/data`. Коли вставити флешку, копіює на неї останній бекап і надсилає сповіщення, що її можна виймати. Першого числа щомісяця о 12:00 нагадує вставити флешку |

UUID дисків у `mykola-data-mount-watch` і `mykola-backup` прив'язані до конкретного сервера.

## Встановлення

```bash
make server-install
```

Команда оновлює скрипти, служби systemd (разом із `mykola-miniapp.service`) і правило polkit, вмикає `mykola-hoststats.timer`, `mykola-disk-health.timer`, `mykola-disk-scan.timer`, `mykola-backup-reminder.timer`, `mykola-vpn-port.timer` і `mykola-vpn-routing` та перезапускає `mykola-upswatch`. Файлів нижче вона не чіпає. Зміни у службі miniapp почнуть діяти після `make restart`.

Правило `polkit/50-mykola-power.rules` дозволяє користувачу `mykola` вимикати й перезавантажувати сервер без sudo. Служба miniapp пише лише у `storage/` і не може використати sudo.

Правило `udev/60-mykola-trim.rules` вмикає TRIM для USB-адаптера диска `/data` (JMicron `152d:0562`); вільне місце щотижня очищає стандартний `fstrim.timer`. Для іншого адаптера правило не діє: спершу перевір TRIM на пробному файлі, потім додай його ID.

Усі скрипти лежать у `/usr/local/sbin`.

## Тунель Cloudflare

`cloudflared.service` працює від окремого користувача `cloudflared`. Адреси описані в `/etc/cloudflared/config.yml`, після зміни: `sudo systemctl restart cloudflared`.

## Повна перевірка `/data`

```bash
sudo systemctl start --no-block mykola-disk-scan
```

Запускається сама 15 числа о 04:00, командою вище — будь-коли. Читає кожен файл і нічого не змінює. Триває кілька годин, результат приходить сповіщенням.

## Файли, яких немає в git

| Файл | Вміст |
|---|---|
| `/etc/mykola-upswatch.conf` | Пороги UPS, зразок у `mykola-upswatch.conf.example` |
| `/etc/mykola-pwa.header` | `Authorization: Bearer <токен>`, токен дає `mykola-miniapp hook-token` |
| `/etc/mykola-backup.pass` | Пароль від копій на флешці |
| `/etc/cloudflared/` | Адреси й ключ тунелю, читає група `cloudflared` |

Перші три мають належати root і мати права `600`.

На новому сервері після встановлення увімкни служби:

```bash
sudo systemctl enable --now mykola-upswatch mykola-ups-powercut mykola-tempwatch.timer mykola-data-mount-watch.timer mykola-hoststats.timer mykola-disk-health.timer mykola-disk-scan.timer mykola-backup-reminder.timer mykola-vpn-port.timer mykola-vpn-routing mykola-backup.timer cloudflared mykola-miniapp
```

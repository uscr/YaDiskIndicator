[In English](README_en.md)

# Yandex Disk indicator

Иконка в трее GNOME со статусом синхронизации
[Яндекс-диска для Linux](https://yandex.ru/support/yandex-360/customers/disk/desktop/linux/ru/).

![Иконки](icons/preview.png)

Слева направо: синхронизировано; синхронизация или индексация; ошибка; клиент не
отвечает или статус неизвестен.

## Меню

    Ошибка синхронизации
    Ошибка: server failure
    Файл: concepts.py (3D/Модели/Юсичай/Лоток для пакетиков)   ← клик: показать в папке
    ───
    Занято 517.09 GB из 1.26 TB
    Свободно 776.91 GB
    ───
    Последние файлы ▸                                          ← клик: открыть файл
    ───
    Выход

При переходе в ошибку приходит уведомление — одно на каждую новую ошибку: при
ошибке клиент раз в пару минут уходит в `busy` и возвращается в `error`, поэтому
ошибка считается снятой только после `idle`.

## Как работает

- Статус — из `<каталог диска>/.sync/status`, его клиент переписывает при
  каждой смене состояния. Файл проверяется раз в 2 секунды без запуска процессов.
- Подробности — `yandex-disk status`: при каждой смене статуса и раз в
  `-interval` (30 с).

## Параметры

    yadiskindicator [-dir ~/Yandex-disk] [-cmd yandex-disk] [-interval 30s]

`-cmd` — команда клиента, к ней дописывается `status`. Если клиент работает в
докере ([yadiskdocker](https://gitlab.uscr.ru/public-projects/yadiskdocker)),
это обёртка с `docker exec`: роль `yandex-disk` кладёт её в `/usr/bin/yandex-disk`.

## Сборка и установка

Статический бинарник без cgo: трей работает через D-Bus (StatusNotifierItem +
dbusmenu, библиотека `fyne.io/systray`). В Ubuntu нужно расширение
`ubuntu-appindicators@ubuntu.com` (стоит по умолчанию).

    go test ./...
    CGO_ENABLED=0 go build -o .build/yadiskindicator .

CI собирает образ `FROM scratch` с одним `/yadiskindicator` (amd64 и arm64) с
тегом из короткого sha коммита. На машины его ставит роль ansible `tray_apps`:
достаёт бинарник из образа и запускает юнитом `systemd --user` в графической
сессии.

Иконки — `icons/*.svg`, PNG и превью перерисовывает `icons/render.sh`.

## Контакты

Telegram [UsCr0](https://t.me/UsCr0)

[По-русски](README.md)

# Yandex Disk indicator

A GNOME tray icon showing the sync status of the
[Yandex Disk Linux client](https://yandex.ru/support/yandex-360/customers/disk/desktop/linux/ru/).

![Icons](icons/preview.png)

Left to right: synced; syncing or indexing; error; client not responding or
unknown status.

The menu shows the status, the error text and the file it happened on (click
to show it in the file manager), used and free space, and the last synced
files (click to open). A desktop notification is sent once per new error.

## How it works

- The status is read from `<disk dir>/.sync/status`, which the client rewrites
  on every state change (checked every 2 seconds, no processes spawned).
- Details come from `yandex-disk status` on every status change and every
  `-interval` (30 s).

## Usage

    yadiskindicator [-dir ~/Yandex-disk] [-cmd yandex-disk] [-interval 30s]

`-cmd` is the client command, `status` is appended to it. For a client running
in Docker it is a `docker exec` wrapper.

## Build

A static Go binary without cgo: the tray icon talks D-Bus directly
(StatusNotifierItem + dbusmenu via `fyne.io/systray`). On Ubuntu the
`ubuntu-appindicators@ubuntu.com` extension is required (installed by default).

    go test ./...
    CGO_ENABLED=0 go build -o .build/yadiskindicator .

CI builds a `FROM scratch` image containing just `/yadiskindicator` (amd64 and
arm64), tagged with the short commit sha.

## Contact

Telegram [UsCr0](https://t.me/UsCr0)

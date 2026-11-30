// yadiskindicator — статус синхронизации Яндекс-диска в трее.
//
// Статус берётся из <каталог диска>/.sync/status (проверка раз в 2 секунды,
// без запуска процессов). Подробности — ошибка, место, последние файлы — из
// `yandex-disk status` при каждой смене статуса и раз в -interval.
package main

import (
	"context"
	_ "embed"
	"flag"
	"fmt"
	_ "image/png"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"fyne.io/systray"
)

var (
	//go:embed icons/idle.png
	iconIdle []byte
	//go:embed icons/sync.png
	iconSync []byte
	//go:embed icons/error.png
	iconError []byte
	//go:embed icons/unknown.png
	iconUnknown []byte
)

const (
	lastSlots = 10 // сколько последних файлов показывать
	titleMax  = 60 // длина текста ошибки клиента в пункте меню
)

type app struct {
	dir      string
	cmd      string
	interval time.Duration

	status, errText, errPath *systray.MenuItem
	used, free               *systray.MenuItem
	lastRoot                 *systray.MenuItem
	lastItems                [lastSlots]*systray.MenuItem

	// details и notified трогает только горутина loop; клики по меню приходят
	// туда же через clicks, поэтому блокировки не нужны.
	details  Details
	notified string // ключ ошибки, о которой уже было уведомление
	clicks   chan func(Details)
}

func main() {
	home, _ := os.UserHomeDir()
	dir := flag.String("dir", filepath.Join(home, "Yandex-disk"), "каталог Яндекс-диска")
	cmd := flag.String("cmd", "yandex-disk", "клиент Яндекс-диска (к нему дописывается status)")
	interval := flag.Duration("interval", 30*time.Second, "как часто перечитывать место и последние файлы")
	flag.Parse()
	log.SetFlags(0) // время пишет journald

	a := &app{dir: *dir, cmd: *cmd, interval: *interval, clicks: make(chan func(Details))}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() { <-sig; systray.Quit() }()

	systray.Run(a.onReady, nil)
}

func (a *app) onReady() {
	systray.SetIcon(iconUnknown)
	systray.SetTitle("Яндекс-диск")
	systray.SetTooltip("Яндекс-диск")

	a.status = disabled(systray.AddMenuItem("Получаю статус…", ""))
	a.errText = hidden(disabled(systray.AddMenuItem("", "")))
	a.errPath = hidden(systray.AddMenuItem("", "Показать файл в папке"))
	a.click(a.errPath, func(d Details) {
		if d.ErrorPath != "" {
			showInFolder(filepath.Join(a.dir, d.ErrorPath))
		}
	})

	systray.AddSeparator()
	a.used = hidden(disabled(systray.AddMenuItem("", "")))
	a.free = hidden(disabled(systray.AddMenuItem("", "")))

	systray.AddSeparator()
	a.lastRoot = hidden(systray.AddMenuItem("Последние файлы", ""))
	for i := range a.lastItems {
		it := hidden(a.lastRoot.AddSubMenuItem("", ""))
		a.lastItems[i] = it
		a.click(it, func(d Details) {
			if i < len(d.Last) {
				open(filepath.Join(a.dir, d.Last[i].Path))
			}
		})
	}

	systray.AddSeparator()
	quit := systray.AddMenuItem("Выход", "")
	go func() {
		for range quit.ClickedCh {
			systray.Quit()
		}
	}()

	go a.loop()
}

func disabled(it *systray.MenuItem) *systray.MenuItem { it.Disable(); return it }
func hidden(it *systray.MenuItem) *systray.MenuItem   { it.Hide(); return it }

// click передаёт обработчик в loop, чтобы он работал с актуальными Details
// без блокировок.
func (a *app) click(it *systray.MenuItem, f func(Details)) {
	go func() {
		for range it.ClickedCh {
			a.clicks <- f
		}
	}()
}

func (a *app) loop() {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	var (
		fileStatus string // последнее прочитанное из .sync/status — только чтобы заметить смену
		refreshed  time.Time
		lastErr    string
	)
	for first := true; ; first = false {
		if !first {
			select {
			case f := <-a.clicks:
				f(a.details)
				continue
			case <-tick.C:
			}
		}

		cur := readStatus(a.dir)
		if !first && cur == fileStatus && time.Since(refreshed) < a.interval {
			continue
		}
		fileStatus, refreshed = cur, time.Now()

		d, err := runStatus(context.Background(), a.cmd, 20*time.Second)
		status := cur
		if err == nil {
			a.details = d
			status = d.Core // свежий вывод клиента главнее файла
			lastErr = ""
		} else if err.Error() != lastErr {
			lastErr = err.Error()
			log.Printf("%s status: %v", a.cmd, err)
		}
		a.render(status, err)
	}
}

func (a *app) render(status string, detailsErr error) {
	d := a.details
	switch {
	case detailsErr != nil:
		systray.SetIcon(iconUnknown)
		a.status.SetTitle("Клиент не отвечает: " + shorten(detailsErr.Error(), titleMax))
	default:
		systray.SetIcon(iconFor(status))
		title := translate(status)
		if (status == "busy" || status == "index") && d.Progress != "" {
			title += ": " + d.Progress
		}
		a.status.SetTitle(title)
	}
	systray.SetTooltip("Яндекс-диск: " + translate(status))

	// Ошибка: пункты в меню и одно уведомление на каждую новую ошибку. Клиент при
	// ошибке каждые пару минут уходит в busy и возвращается в error, поэтому
	// уведомление «забывается» только после idle.
	if detailsErr == nil && d.Core == "error" && d.Error != "" {
		a.errText.SetTitle("Ошибка: " + d.Error)
		a.errText.Show()
		if d.ErrorPath != "" {
			a.errPath.SetTitle("Файл: " + itemTitle(d.ErrorPath))
			a.errPath.Show()
		} else {
			a.errPath.Hide()
		}
		if key := d.Error + "\x00" + d.ErrorPath; key != a.notified {
			a.notified = key
			body := d.Error
			if d.ErrorPath != "" {
				body += "\n" + d.ErrorPath
			}
			notify("Яндекс-диск: ошибка синхронизации", body)
		}
	} else {
		a.errText.Hide()
		a.errPath.Hide()
		if status == "idle" {
			a.notified = ""
		}
	}

	if d.Total != "" {
		a.used.SetTitle(fmt.Sprintf("Занято %s из %s", d.Used, d.Total))
		a.free.SetTitle("Свободно " + d.Available)
		a.used.Show()
		a.free.Show()
	}

	for i, it := range a.lastItems {
		if i < len(d.Last) {
			it.SetTitle(itemTitle(d.Last[i].Path))
			it.Show()
		} else {
			it.Hide()
		}
	}
	if len(d.Last) > 0 {
		a.lastRoot.Show()
	} else {
		a.lastRoot.Hide()
	}
}

func iconFor(status string) []byte {
	switch status {
	case "idle":
		return iconIdle
	case "busy", "index":
		return iconSync
	case "error":
		return iconError
	default:
		return iconUnknown
	}
}

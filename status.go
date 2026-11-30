package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Details — разобранный вывод `yandex-disk status`.
type Details struct {
	Core      string // Synchronization core status: idle, busy, index, error, …
	Error     string
	ErrorPath string // относительно корня диска
	Progress  string
	Total     string
	Used      string
	Available string
	Last      []Item
}

// Item — последний синхронизированный файл или каталог (путь от корня диска).
type Item struct {
	Dir  bool
	Path string
}

func parseStatus(out string) Details {
	var d Details
	inLast := false
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if line == "Last synchronized items:" {
			inLast = true
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		val = unquote(strings.TrimSpace(val))
		if inLast {
			switch key {
			case "file":
				d.Last = append(d.Last, Item{Path: val})
			case "directory":
				d.Last = append(d.Last, Item{Dir: true, Path: val})
			}
			continue
		}
		switch key {
		case "Synchronization core status":
			d.Core = val
		case "Error":
			d.Error = val
		case "Path":
			d.ErrorPath = val
		case "Sync progress":
			d.Progress = val
		case "Total":
			d.Total = val
		case "Used":
			d.Used = val
		case "Available":
			d.Available = val
		}
	}
	return d
}

func unquote(s string) string {
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return s
}

// readStatus — текущий статус из <каталог диска>/.sync/status: клиент
// переписывает этот файл при каждой смене состояния. Внутри две строки —
// номер экземпляра и статус («1\nbusy»), берём последнюю. Пусто, если файла нет.
func readStatus(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, ".sync", "status"))
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// runStatus вызывает `<cmd> status`. cmd — строка через пробелы: на хостах, где
// клиент живёт в докере, это обёртка /usr/bin/yandex-disk с docker exec.
func runStatus(ctx context.Context, cmd string, timeout time.Duration) (Details, error) {
	argv := strings.Fields(cmd)
	if len(argv) == 0 {
		return Details{}, errors.New("не задана команда клиента")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	c := exec.CommandContext(ctx, argv[0], append(argv[1:], "status")...)
	var stdout, stderr bytes.Buffer
	c.Stdout, c.Stderr = &stdout, &stderr
	err := c.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Details{}, fmt.Errorf("нет ответа за %s", timeout)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String() + "\n" + stdout.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = strings.TrimSpace(msg[i+1:])
		}
		if msg == "" {
			msg = err.Error()
		}
		return Details{}, errors.New(msg)
	}
	d := parseStatus(stdout.String())
	if d.Core == "" {
		return d, errors.New("в выводе нет статуса синхронизации")
	}
	return d, nil
}

var statusText = map[string]string{
	"idle":               "Синхронизировано",
	"busy":               "Синхронизация",
	"index":              "Индексация",
	"error":              "Ошибка синхронизации",
	"no internet access": "Нет подключения к интернету",
	"paused":             "Синхронизация приостановлена",
}

func translate(status string) string {
	if t, ok := statusText[status]; ok {
		return t
	}
	if status == "" {
		return "Статус неизвестен"
	}
	return status
}

// itemTitle — подпись для пункта меню: имя файла, затем каталог в скобках.
// Пути последних файлов обычно начинаются одинаково, различаются концом.
func itemTitle(p string) string {
	name, dir := filepath.Base(p), filepath.Dir(p)
	if dir == "." || dir == "/" {
		return shorten(name, 50)
	}
	return fmt.Sprintf("%s (%s)", shorten(name, 50), shorten(dir, 40))
}

// shorten режет длинный путь посередине, чтобы пункт меню не растягивался на пол-экрана.
func shorten(s string, max int) string {
	r := []rune(s)
	if len(r) <= max || max < 5 {
		return s
	}
	head := (max - 1) / 3
	tail := max - 1 - head
	return string(r[:head]) + "…" + string(r[len(r)-tail:])
}

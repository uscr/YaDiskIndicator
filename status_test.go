package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseStatusError(t *testing.T) {
	out := `Synchronization core status: error
Error: server failure
Path: '3D/Модели/Юсичай/Лоток для пакетиков/concepts.py'
Path to Yandex.Disk directory: '/data'
	Total: 1.26 TB
	Used: 517.09 GB
	Available: 776.91 GB
	Max file size: 50 GB
	Trash size: 0 B

Last synchronized items:
	file: 'temp/Открытки/все обороты.pdf'
	directory: 'temp/Открытки: сборка'
`
	want := Details{
		Core:      "error",
		Error:     "server failure",
		ErrorPath: "3D/Модели/Юсичай/Лоток для пакетиков/concepts.py",
		Total:     "1.26 TB",
		Used:      "517.09 GB",
		Available: "776.91 GB",
		Last: []Item{
			{Path: "temp/Открытки/все обороты.pdf"},
			{Dir: true, Path: "temp/Открытки: сборка"},
		},
	}
	if got := parseStatus(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("parseStatus:\n got %+v\nwant %+v", got, want)
	}
}

func TestParseStatusBusy(t *testing.T) {
	out := "Synchronization core status: busy\nSync progress: 1.08 MB/ 5.95 MB (18 %)\nPath to Yandex.Disk directory: '/data'\n"
	got := parseStatus(out)
	if got.Core != "busy" || got.Progress != "1.08 MB/ 5.95 MB (18 %)" || got.ErrorPath != "" {
		t.Fatalf("parseStatus: %+v", got)
	}
}

func TestShorten(t *testing.T) {
	if got := shorten("коротко", 20); got != "коротко" {
		t.Errorf("короткая строка изменилась: %q", got)
	}
	if got, want := shorten("3D/Модели/Юсичай/Лоток для пакетиков/concepts.py", 20), "3D/Мод…в/concepts.py"; got != want {
		t.Errorf("shorten = %q, want %q", got, want)
	}
}

func TestItemTitle(t *testing.T) {
	cases := map[string]string{
		"concepts.py": "concepts.py",
		"3D/Модели/Юсичай/Лоток для пакетиков/concepts.py":                               "concepts.py (3D/Модели/Юсичай/Лоток для пакетиков)",
		"temp/Открытки Ozon — Новый год 2027/_сборка/out/photo_selphy/02 — снежинки.jpg": "02 — снежинки.jpg (temp/Открытки…7/_сборка/out/photo_selphy)",
	}
	for in, want := range cases {
		if got := itemTitle(in); got != want {
			t.Errorf("itemTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReadStatus(t *testing.T) {
	dir := t.TempDir()
	if got := readStatus(dir); got != "" {
		t.Fatalf("нет файла: %q", got)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".sync"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".sync", "status"), []byte("1\nno internet access\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := readStatus(dir); got != "no internet access" {
		t.Fatalf("readStatus = %q", got)
	}
}

func TestTranslate(t *testing.T) {
	cases := map[string]string{"idle": "Синхронизировано", "": "Статус неизвестен", "weird": "weird"}
	for in, want := range cases {
		if got := translate(in); got != want {
			t.Errorf("translate(%q) = %q, want %q", in, got, want)
		}
	}
}

package main

import (
	"log"
	"net/url"
	"os/exec"
	"path/filepath"

	"github.com/godbus/dbus/v5"
)

// notify показывает уведомление GNOME (org.freedesktop.Notifications).
func notify(summary, body string) {
	log.Printf("%s: %s", summary, body)
	conn, err := dbus.SessionBus()
	if err != nil {
		log.Printf("уведомление не отправлено: %v", err)
		return
	}
	call := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications").Call(
		"org.freedesktop.Notifications.Notify", 0,
		"Яндекс-диск", uint32(0), "folder-remote", summary, body,
		[]string{}, map[string]dbus.Variant{}, int32(-1))
	if call.Err != nil {
		log.Printf("уведомление не отправлено: %v", call.Err)
	}
}

// open открывает файл или каталог приложением по умолчанию.
func open(path string) {
	cmd := exec.Command("xdg-open", path)
	if err := cmd.Start(); err != nil {
		log.Printf("xdg-open %s: %v", path, err)
		return
	}
	go cmd.Wait()
}

// showInFolder открывает каталог файла в файловом менеджере и выделяет сам файл
// (org.freedesktop.FileManager1), при неудаче — просто открывает каталог.
func showInFolder(path string) {
	if conn, err := dbus.SessionBus(); err == nil {
		uri := (&url.URL{Scheme: "file", Path: path}).String()
		call := conn.Object("org.freedesktop.FileManager1", "/org/freedesktop/FileManager1").Call(
			"org.freedesktop.FileManager1.ShowItems", 0, []string{uri}, "")
		if call.Err == nil {
			return
		}
		log.Printf("ShowItems %s: %v", path, call.Err)
	}
	open(filepath.Dir(path))
}

package main

import (
    log "github.com/sirupsen/logrus"
)

func main() {
    log.SetFormatter(&log.JSONFormatter{})

    log.Info("Aplikasi mulai")
    log.Warn("Hati-hati ada warning")
    log.Error("Ini error contoh")
}

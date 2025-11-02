package main

import (
	"log"
	"t1/pkg/db"
	"t1/pkg/server"
)

const (
	basePort = 7540
	webDir   = "./web"
)

func main() {
	if err := db.Init(); err != nil {
		log.Fatalf("Ошибка инициализации БД: %v", err)
	}
	defer db.Close()

	err := server.Start(basePort, webDir)
	if err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}

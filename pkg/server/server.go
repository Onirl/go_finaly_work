package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"t1/pkg/api"
)

func Start(basePort int, webDir string) error {
	api.Init()
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	port := getPort()
	if port == 0 {
		port = basePort
	}
	addr := fmt.Sprintf(":%d", port)

	log.Printf("Запуск веб-сервера на http://localhost:%d", port)

	return http.ListenAndServe(addr, nil)
}

func getPort() int {
	portStr := os.Getenv("TODO_PORT")
	if portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err == nil && port > 0 && port < 65536 {
			return port
		}
	}
	return 0
}

package monitorurl

import (
	"fmt"
	"os"
	"time"
)

const defaultInterval = 10 * time.Second

func LaunchMonitor() {
	if len(os.Args) < 2 {
		fmt.Println("Usage : go run ./cmd <url> [intervalle], exemple : go run ./cmd https://example.com 10s")
		os.Exit(1)
	}

	url := os.Args[1]
	interval := defaultInterval

	if len(os.Args) >= 3 {
		d, err := time.ParseDuration(os.Args[2])
		if err != nil || d <= 0 {
			fmt.Println("Intervalle invalide, exemples valides : 10s, 5m, 1h")
			os.Exit(1)
		}
		interval = d
	}

	for {
		status, err := Monitor(url)
		if err != nil {
			fmt.Println("Erreur :", err)
		} else {
			fmt.Println("Site disponible, status code :", status)
		}

		time.Sleep(interval)
	}
}

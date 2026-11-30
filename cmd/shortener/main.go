// Command shortener запускает сервис сокращения URL.
package main

import (
	"fmt"
	"log"
	_ "net/http/pprof"

	"github.com/apnaumov/url-shortener.git/internal/server"
)

// Информация о сборке; задаётся через -ldflags "-X main.buildVersion=...".
var (
	buildVersion string
	buildDate    string
	buildCommit  string
)

func valueOrNA(v string) string {
	if v == "" {
		return "N/A"
	}
	return v
}

func main() {
	fmt.Printf("Build version: %s\n", valueOrNA(buildVersion))
	fmt.Printf("Build date: %s\n", valueOrNA(buildDate))
	fmt.Printf("Build commit: %s\n", valueOrNA(buildCommit))

	if err := server.StartURLShortenerServer(); err != nil {
		log.Fatal(err)
	}
}

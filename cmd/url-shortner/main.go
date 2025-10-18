package main

import (
	"fmt"
	"url-shortner/internal/config"
)

func main() {
	// init config: cleanenv
	cfg := config.MustLoad()
	fmt.Println(cfg)

	// TODO: init logger: slog

	// TODO: init storage: sqlite

	// TODO: init router: chi, render

	// TODO: run server
}

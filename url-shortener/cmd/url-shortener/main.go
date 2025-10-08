package urlshortener

import (
	"fmt"
	"log/slog"
	"os"
	"url-shortener/intarnal/config"
)

const (
	envLocal = "local"
	envProd  = "prod"
	envDev   = "dev"
)

func main() {

	cfg := config.MustLoad()

	fmt.Println(cfg)

	//: init logger :slog

	log := setupLogger(cfg.Env)

	log.Info("Starting URL Shortener Service", slog.String("env", cfg.Env))

	log.Debug("debug messages are enabled")
	//: init storage : sqllite
	//: init router : chi
	//: start server
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log

}

package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/support/ollama"
)

type Services struct {
	Ollama *ollama.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Ollama: ollama.New(
			env.Value("OLLAMA_URL", "http://127.0.0.1:11434", ollama.ParseURL),
			env.String("OLLAMA_MODEL", "medgemma2:latest"),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

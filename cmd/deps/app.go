package deps

import (
	"context"

	"github.com/milito-78/todolist_challenge/configs"
)

type App struct {
	//config
	Config configs.Config

	//services

}

func New(ctx context.Context, r *Requirements) *App {
	//Resolve repositories

	//Resolve Service

	return &App{
		Config: r.Config,
	}
}

// @title Todo List API
// @version 1.0
// @description This is a Todo List API server built with Go and Echo framework.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

// @schemes http https
package main

import (
	"context"

	"github.com/milito-78/todolist_challenge/cmd/migration"
	"github.com/milito-78/todolist_challenge/cmd/server"
	_ "github.com/milito-78/todolist_challenge/docs"
	"github.com/milito-78/todolist_challenge/pkg"
	"github.com/spf13/cobra"
)

var (
	env string
)

func main() {
	Execute(context.Background())
}

var rootCmd = &cobra.Command{
	Use:   "todolist",
	Short: "Todo-List service",
}

func Execute(ctx context.Context) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "main@Execute")
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		logger.Error("fatal error", "err", err)
		panic(err)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.
	rootCmd.PersistentFlags().StringVarP(&env, "env", "e", "", "Environment (local|staging|prod)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	rootCmd.AddCommand(
		server.Cmd,
		migration.Cmd,
	)
}

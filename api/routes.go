package api

import (
	echoSwagger "github.com/swaggo/echo-swagger"
)

func (r *Router) httpRoutes() {

	r.echo.GET("health", r.handler.Health)
	r.echo.GET("metrics", r.handler.Metrics())

	// Swagger documentation
	r.echo.GET("/swagger/*", echoSwagger.WrapHandler)

	todo := r.echo.Group("/todo")
	{
		todo.POST("", r.handler.TodoItemHandler.Create)
		todo.GET("", r.handler.TodoItemHandler.List)
		todo.PUT("/:uuid", r.handler.TodoItemHandler.Update)
		todo.DELETE("/:uuid", r.handler.TodoItemHandler.Delete)
		todo.GET("/:uuid", r.handler.TodoItemHandler.Show)
	}
}

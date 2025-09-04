package api

func (r *Router) httpRoutes() {

	r.echo.GET("health", r.handler.Health)
	r.echo.GET("metrics", r.handler.Metrics())
	todo := r.echo.Group("/todo")
	{
		todo.POST("", r.handler.TodoItemHandler.Create)
		todo.GET("", r.handler.TodoItemHandler.List)
		todo.PUT("/:uuid", r.handler.TodoItemHandler.Update)
		todo.DELETE("/:uuid", r.handler.TodoItemHandler.Delete)
		todo.GET("/:uuid", r.handler.TodoItemHandler.Show)
	}
}

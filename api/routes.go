package api

func (r *Router) httpRoutes() {

	r.echo.GET("health", r.handler.Health)
	r.echo.GET("metrics", r.handler.Metrics())

	v1 := r.echo.Group("/v1")
	_ = v1
}

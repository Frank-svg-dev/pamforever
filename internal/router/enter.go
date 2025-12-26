package router

type RouterGroup struct {
	HealthRouter
	AgentRouter
}

var RouteGroupApp = new(RouterGroup)

package server

import (
	"log"

	"github.com/Frank-svg-dev/pamforever/internal/middleware"
	pamRouter "github.com/Frank-svg-dev/pamforever/internal/router"
	"github.com/gin-gonic/gin"
	"github.com/go-kratos/blades"
)

func setupRouter(agent blades.Agent) *gin.Engine {
	router := gin.Default()
	pRouter := pamRouter.RouteGroupApp

	log.Println("register swagger handle")

	PublicGroup := router.Group("/")
	PublicGroup.Use().Use(middleware.AgentMiddleware(agent))
	{
		pRouter.InitHealthApiGroupRoutes(PublicGroup)
		pRouter.InitAgentApiGroupRoutes(PublicGroup)
	}

	PrivateGroup := router.Group("/")
	PrivateGroup.Use().Use(middleware.AgentMiddleware(agent))
	{

	}

	log.Println("router register success")
	return router
}

// RunServer 启动服务器
func RunServer() {
	r := setupRouter(agentRun())
	r.Run(":" + "8000")
}

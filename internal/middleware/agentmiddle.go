package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/go-kratos/blades"
)

func AgentMiddleware(agent blades.Agent) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("pamforever_agent", agent)
		c.Next()
	}
}

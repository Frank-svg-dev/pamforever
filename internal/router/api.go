package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-kratos/blades"
)

type HealthRouter struct{}

func (h *HealthRouter) InitHealthApiGroupRoutes(router *gin.RouterGroup) {

	healthRouter := router.Group("")
	{
		healthRouter.GET("agent_health", func(c *gin.Context) {
			val, exists := c.Get("pamforever_agent")
			if !exists {
				c.String(http.StatusInternalServerError, "❌ 完了，Agent 没塞进来！")
				return
			}
			if _, ok := val.(blades.Agent); ok {
				c.String(http.StatusOK, "✅ 成功！Agent 已就位，可以开始干活了。")
			} else {
				c.String(http.StatusInternalServerError, "❌ 类型不对，塞进来的不是 Agent")
			}
		})

		healthRouter.GET("ping", func(c *gin.Context) {
			c.String(http.StatusOK, "pong")
		})
	}
}

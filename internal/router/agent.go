package router

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Frank-svg-dev/pamforever/internal/api"
	"github.com/gin-gonic/gin"
	"github.com/go-kratos/blades"
)

type AgentRouter struct{}

func (h *AgentRouter) InitAgentApiGroupRoutes(router *gin.RouterGroup) {

	agentRouter := router.Group("agent")
	agentApi := api.ApiGroupApp.AgentApi
	{
		agentRouter.GET("agent_test", func(c *gin.Context) {
			val, exists := c.Get("pamforever_agent")
			if !exists {
				c.String(http.StatusInternalServerError, "❌ 完了，Agent 没塞进来！")
				return
			}
			if _, ok := val.(blades.Agent); !ok {
				c.String(http.StatusInternalServerError, "❌ 类型不对，塞进来的不是 Agent")
				return
			}

			input := blades.UserMessage("你是谁?")
			runner := blades.NewRunner(val.(blades.Agent))
			output, err := runner.Run(context.Background(), input)
			if err != nil {
				fmt.Println(err)
				c.String(http.StatusInternalServerError, "❌ 完了，Agent 没跑起来！")
				return
			}

			c.String(http.StatusOK, fmt.Sprintf("接口回答： %s", output.Text()))

		})

		agentRouter.GET("chat", agentApi.ChatAgentApi)
	}
}

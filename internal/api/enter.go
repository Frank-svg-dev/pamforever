package api

import "github.com/Frank-svg-dev/pamforever/internal/api/agent"

type ApiGroup struct {
	agent.AgentApi
}

var ApiGroupApp = new(ApiGroup)

var ()

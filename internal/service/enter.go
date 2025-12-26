package service

import "github.com/Frank-svg-dev/pamforever/internal/service/agent"

type ServiceGroup struct {
	agent.AgentServiceGroup
}

var ServiceGroupApp = new(ServiceGroup)

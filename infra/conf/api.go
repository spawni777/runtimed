package conf

import (
	"strings"

	"runtimed.local/core/module-v1/app/commander"
	loggerservice "runtimed.local/core/module-v1/app/log/command"
	observatoryservice "runtimed.local/core/module-v1/app/observatory/command"
	handlerservice "runtimed.local/core/module-v1/app/proxyman/command"
	routerservice "runtimed.local/core/module-v1/app/router/command"
	statsservice "runtimed.local/core/module-v1/app/stats/command"
	"runtimed.local/core/module-v1/common/errors"
	"runtimed.local/core/module-v1/common/serial"
)

type APIConfig struct {
	Tag      string   `json:"tag"`
	Listen   string   `json:"listen"`
	Services []string `json:"services"`
}

func (c *APIConfig) Build() (*commander.Config, error) {
	if c.Tag == "" {
		return nil, errors.New("API tag can't be empty.")
	}

	services := make([]*serial.TypedMessage, 0, 16)
	for _, s := range c.Services {
		switch strings.ToLower(s) {
		case "reflectionservice":
			services = append(services, serial.ToTypedMessage(&commander.ReflectionConfig{}))
		case "handlerservice":
			services = append(services, serial.ToTypedMessage(&handlerservice.Config{}))
		case "loggerservice":
			services = append(services, serial.ToTypedMessage(&loggerservice.Config{}))
		case "statsservice":
			services = append(services, serial.ToTypedMessage(&statsservice.Config{}))
		case "observatoryservice":
			services = append(services, serial.ToTypedMessage(&observatoryservice.Config{}))
		case "routingservice":
			services = append(services, serial.ToTypedMessage(&routerservice.Config{}))
		}
	}

	return &commander.Config{
		Tag:     c.Tag,
		Listen:  c.Listen,
		Service: services,
	}, nil
}

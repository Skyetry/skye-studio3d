package main

import (
	common "github.com/skye3d/common"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var Logger *zap.Logger

func InitLogger(serviceName ...string) error {
	name := "models-service"

	if len(serviceName) > 0 && serviceName[0] != "" {
		name = serviceName[0]
	}

	if err := common.InitLogger(name); err != nil {
		return err
	}

	Logger = common.Logger
	return nil
}

func RequestLogger() gin.HandlerFunc {
	return common.RequestLogger()
}

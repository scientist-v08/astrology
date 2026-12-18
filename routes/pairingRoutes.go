package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/scientist-v08/bphs/controller"
	"github.com/scientist-v08/bphs/middleware"
)

func RegisterPairingRoutes(r *gin.Engine) {
	r.POST("/v1/pairing", middleware.AuthMiddleware(), controller.PairingHandler)
	r.POST("/v1/pairingTara", middleware.AuthMiddleware(), controller.TaraGandler)
}

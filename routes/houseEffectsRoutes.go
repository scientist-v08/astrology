package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/scientist-v08/bphs/controller"
	"github.com/scientist-v08/bphs/middleware"
)

func RegisterHouseEffectsRoutes(r *gin.Engine) {
	r.POST("/v1/houseEffects", middleware.AuthMiddleware(), controller.GetAllHouseEffects)
	r.POST("/v1/bhavaEffects", middleware.AuthMiddleware(), controller.BhavaLordEffectsHandler)
}

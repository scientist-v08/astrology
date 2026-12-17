package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/scientist-v08/bphs/controller"
	"github.com/scientist-v08/bphs/middleware"
)

func RegisterShadbalaEffectsRoutes(r *gin.Engine) {
	r.POST("/v1/sthanaBalaOrKaalaBala", middleware.AuthMiddleware(), controller.SthanaBalaOrKaalaBalaCalculator)
	r.POST("/v1/sthanaBalaOrKaalaBalaGreater", middleware.AuthMiddleware(), controller.IsSthanaGreaterOrKaala)
	r.POST("/v1/shadbalaranks", middleware.AuthMiddleware(), controller.PureShadbalaRank)
	r.POST("/v1/digorchestaranks", middleware.AuthMiddleware(), controller.DigBalaOrChestaBalaCalculator)
	r.POST("/v1/ayanaranks", middleware.AuthMiddleware(), controller.AyanaBalaRanks)
}

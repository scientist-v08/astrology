package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/scientist-v08/bphs/controller"
	"github.com/scientist-v08/bphs/middleware"
)

func RegisterDobRoutes(r *gin.Engine) {
	r.POST("/v1/dob", middleware.AuthMiddleware(), controller.DobForAll)
	r.GET("/v1/autocomplete", middleware.AuthMiddleware(), controller.SearchPlaces)
}

package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/scientist-v08/bphs/controller"
	"github.com/scientist-v08/bphs/middleware"
)

func RegisterUpagrahaRoutes(r *gin.Engine) {
	r.POST("/v1/upagrahas", middleware.AuthMiddleware(), controller.UpagraHandler)
}

package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/scientist-v08/bphs/controller"
	"github.com/scientist-v08/bphs/middleware"
)

func RegisterConditionalDasa(r *gin.Engine) {
	r.POST("/v1/conditional-dasa", middleware.AuthMiddleware(), controller.ConditionalDasaController)
}

package routes

import (
	helloworld "github.com/andrewronscki/impl-golang-teste/internal/user/features/hello-world"
	"github.com/gin-gonic/gin"
)

func Map(g *gin.RouterGroup) {
	g.POST("", helloworld.Handler)
}

package routes

import (
	_ "github.com/andrewronscki/impl-golang-teste/api"
	userroutes "github.com/andrewronscki/impl-golang-teste/internal/user/routes"
	"github.com/andrewronscki/lib-golang-teste/pkg/commons/config"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	env := config.Env.GetString("GOLANG_ENV")

	if env != "production" {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	api := r.Group("/api")
	{
		userroutes.Map(api.Group("/user"))
	}

	return r
}

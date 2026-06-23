package httpserver

import "github.com/gin-gonic/gin"

func NewRouter() *gin.Engine {
	r := gin.New() // no default moddlewares

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.GET("/health", health)

	return r
}

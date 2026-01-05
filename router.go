package main

import (
	"github.com/gin-gonic/gin"
)

type router struct {
	handlers *handlers
	config   *config
}

func (r *router) run() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")
	// router.Use(gin.BasicAuth(gin.Accounts{r.config.username: r.config.password}))
	r.initRoutes(router)
	err := router.Run(":" + r.config.port)
	if err != nil {
		panic(err)
	}
}

func (r *router) initRoutes(router *gin.Engine) {
	router.GET("/", r.handlers.index)
	router.POST("/", r.handlers.download)
}

func newRouter(handlers *handlers, config *config) *router {
	return &router{handlers: handlers, config: config}
}

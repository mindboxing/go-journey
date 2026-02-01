package endpoint

import (
	"github.com/gin-gonic/gin"
	"jt.com/myapp/internal/app_config"
)

func Bind() {
	cfg := app_config.GwCfg
	routes := cfg.Routes
	router := gin.Default()

	// router.GET("/ping", func(c *gin.Context) {
	// 	// call the before
	// 	c.JSON(200, gin.H{
	// 		"message": "pong",
	// 	})
	// 	// call the after
	// })
	for _, r := range routes {
		bindRoute(r, router)
	}
	router.Run()
}

func bindRoute(route app_config.Route, router *gin.Engine) {
	switch route.Method {
	case "GET":
		bindGetRoute(route, router)
	case "POST":
		bindPostRoute(route, router)
	default:
		panic("Invalid " + route.Method)
	}
}

func bindGetRoute(route app_config.Route, router *gin.Engine) {
	// TODO: fix me
	bef0 := app_config.GwCfg.Filters[route.Before[0]]
	aft0 := app_config.GwCfg.Filters[route.After[0]]
	handleFuncs := []gin.HandlerFunc{
		Log(bef0),
		ErrorOut(),
		Dummy(),
		Log(aft0),
	}
	router.GET(route.Path, handleFuncs...)

}

func bindPostRoute(route app_config.Route, router *gin.Engine) {
	router.POST(route.Path,
		Dummy(),
	)
}

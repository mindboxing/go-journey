package endpoint

import (
	"errors"

	"github.com/gin-gonic/gin"
	"jt.com/myapp/internal/app_config"
)

func Bind() {
	cfg := app_config.GwCfg
	routes := cfg.Routes
	router := gin.Default()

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
	cfg := app_config.GwCfg
	var handleFuncs []gin.HandlerFunc
	for _, filterKey := range route.Before {
		filter := cfg.Filters[filterKey]
		handleFuncs = append(handleFuncs, lookupFilter(filter))
	}

	handleFuncs = append(handleFuncs, Dummy())

	for _, filterKey := range route.After {
		filter := cfg.Filters[filterKey]
		handleFuncs = append(handleFuncs, lookupFilter(filter))
	}

	router.GET(route.Path, handleFuncs...)
}

func lookupFilter(filter app_config.Filter) gin.HandlerFunc {
	switch filter.Type {
	case "LOG":
		return Log(filter)
	default:
		panic(errors.New("Unsupported filter " + filter.Type))
	}
}

func bindPostRoute(route app_config.Route, router *gin.Engine) {
	router.POST(route.Path,
		Dummy(),
	)
}

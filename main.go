package main

import (
	"jt.com/myapp/internal/app_config"
	"jt.com/myapp/internal/endpoint"
)

func main() {
	// os.Setenv("APP_ENV", "test")
	// val := os.Getenv("APP_ENV")
	app_config.ReadConfig()
	endpoint.Bind()
}

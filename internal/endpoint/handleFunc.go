package endpoint

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"jt.com/myapp/internal/app_config"
)

func Log(filter app_config.Filter) gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println(filter.Parameter["LOGGER_TOKEN"], c.Request.RequestURI)
		c.Set("V1", "Foo")
	}
}

func Dummy() gin.HandlerFunc {
	return func(c *gin.Context) {
		val, _ := c.Get("V1")
		fmt.Println("Do something for ", c.Request.RequestURI, val)
		c.JSON(200, gin.H{
			"message": "Dummy",
		})
	}
}

func ErrorOut() gin.HandlerFunc {
	return func(c *gin.Context) {
		// c.Error(errors.New("something went wrong"))
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}
}

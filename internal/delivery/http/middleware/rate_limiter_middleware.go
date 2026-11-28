package middleware

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"github.com/ulule/limiter/v3"
	memorystore "github.com/ulule/limiter/v3/drivers/store/memory"
)

func NewRateLimiter(cfg *viper.Viper) gin.HandlerFunc {
	rateStr := cfg.GetString("RATE_LIMIT")
	rate, err := limiter.NewRateFromFormatted(rateStr)
	if err != nil {
		panic(err)
	}

	store := memorystore.NewStore()
	limiterInstance := limiter.New(store, rate)

	return func(c *gin.Context) {
		identifier := c.ClientIP()
		context, err := limiterInstance.Get(c, identifier)
		if err != nil {
			res := utils.FailedResponse(c, http.StatusInternalServerError, constants.InternalServerError, err)
			c.AbortWithStatusJSON(res.StatusCode, res)
			return
		}

		if context.Reached {
			res := utils.FailedResponse(c, http.StatusTooManyRequests, constants.TooManyRequests, err)
			c.AbortWithStatusJSON(res.StatusCode, res)
			return
		}

		c.Next()
	}
}

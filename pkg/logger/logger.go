package logger

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"os"
	"time"
)

func Setup() {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
}

func Middleware() gin.HandlerFunc {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).With().Timestamp().Logger()

	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.RequestURI
		method := c.Request.Method

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		ip := c.ClientIP()
		switch statusCode := c.Writer.Status(); {
		case statusCode < 300:
			logger.Info().Msgf("%s | %s | %s %d %s", ip, method, path, statusCode, latency)
		case statusCode < 500:
			logger.Warn().Msgf("%s | %s | %s %d %s", ip, method, path, statusCode, latency)
		case statusCode >= 500:
			logger.Error().Msgf("%s | %s | %s %d %s", ip, method, path, statusCode, latency)
		}
	}
}

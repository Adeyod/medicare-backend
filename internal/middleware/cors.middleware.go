package middleware

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	allowedOrigins := []string{
		"http://localhost:5173",
		"http://localhost:5174",
		"http://127.0.0.1:5173",
		"http://127.0.0.1:5174",
	}

	// Allow origins to be configured through the environment.
	// Example:
	// ALLOWED_ORIGINS=https://firstai.com,https://app.firstai.com
	if origins := os.Getenv("ALLOWED_ORIGINS"); origins != "" {
		allowedOrigins = nil

		for _, origin := range strings.Split(origins, ",") {
			origin = strings.TrimSpace(origin)

			if origin != "" {
				allowedOrigins = append(allowedOrigins, origin)
			}
		}
	}

	config := cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},

		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Refresh-Token",
		},

		ExposeHeaders: []string{
			"Content-Length",
		},

		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}

	corsHandler := cors.New(config)

	return func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions {
			log.Printf(
                "[CORS DEBUG] Origin=%q Method=%q RequestedHeaders=%q",
                c.GetHeader("Origin"),
                c.GetHeader("Access-Control-Request-Method"),
                c.GetHeader("Access-Control-Request-Headers"),
            )
		}

		corsHandler(c)
	}

	// return cors.New(config)
}

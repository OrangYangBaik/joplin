package middlewares

import (
	"fmt"
	"joplin-backend/utils"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

func JWTMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Missing authorization header",
				})
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Invalid authorization header format",
				})
			}

			claims, err := utils.ValidateJWT(tokenString)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Invalid token",
				})
			}

			c.Set("user_id", claims.UserID)
			c.Set("google_id", claims.GoogleID)
			c.Set("folder_id", claims.FolderID)

			return next(c)
		}
	}
}

func HeaderDumpMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		fmt.Println("---- INCOMING REQUEST ----")
		fmt.Printf("Path: %s\n", c.Request().URL.Path)
		fmt.Println("Headers:")
		for name, headers := range c.Request().Header {
			for _, h := range headers {
				fmt.Printf("  %s: %s\n", name, h)
			}
		}
		fmt.Println("--------------------------")
		return next(c)
	}
}

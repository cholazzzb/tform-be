package middleware

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func MagicLinkAuthMiddleware(supabaseProjectURL, supabaseAnonKey string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing Authorization header")
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid Authorization format")
		}

		// Call Supabase /user endpoint
		req, err := http.NewRequest("GET", fmt.Sprintf("https://%s.supabase.co/auth/v1/user", supabaseProjectURL), nil)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to create request")
		}

		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("apikey", supabaseAnonKey)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "failed to verify token")
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return fiber.NewError(fiber.StatusUnauthorized, fmt.Sprintf("invalid token: %s", string(body)))
		}

		var user struct {
			ID    string `json:"id"`
			Email string `json:"email"`
			Role  string `json:"role"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "failed to parse user info")
		}

		// Store user info in Fiber context
		c.Locals("user_id", user.ID)
		c.Locals("user_email", user.Email)
		c.Locals("user_role", user.Role)

		return c.Next()
	}
}

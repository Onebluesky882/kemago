package middleware

import (
	"context"
	"log"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func NewAuthMiddleware(
	ctx context.Context,
	jwksURL string,
	issuer string,
	audience string,
) (fiber.Handler, error) {

	// Fetch JWKS from Better Auth
	jwks, err := keyfunc.NewDefaultCtx(
		ctx,
		[]string{jwksURL},
	)

	if err != nil {
		return nil, err
	}

	return func(c fiber.Ctx) error {

		// 1. Extract Authorization Header
		authHeader := c.Get(fiber.HeaderAuthorization)

		if authHeader == "" {
			return fiber.ErrUnauthorized
		}

		// 2. Parse Bearer Token
		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return fiber.ErrUnauthorized
		}

		tokenString := parts[1]

		// 3. Verify JWT Signature
		token, err := jwt.Parse(
			tokenString,
			jwks.Keyfunc,
			jwt.WithValidMethods([]string{"EdDSA"}),
			jwt.WithIssuer(issuer),
			jwt.WithAudience(audience),
			jwt.WithExpirationRequired(),
		)

		if err != nil {

			log.Println("JWT VALIDATION ERROR:", err)
			return fiber.ErrUnauthorized
		}

		if !token.Valid {
			log.Println("JWT INVALID")
			return fiber.ErrUnauthorized
		}

		if err != nil || !token.Valid {
			return fiber.ErrUnauthorized
		}

		// 4. Extract Subject (User ID)
		userID, err := token.Claims.GetSubject()

		if err != nil || userID == "" {
			return fiber.ErrUnauthorized
		}

		// 5. Store User ID in Fiber Locals
		c.Locals("userID", userID)

		// 6. Continue
		return c.Next()
	}, nil
}

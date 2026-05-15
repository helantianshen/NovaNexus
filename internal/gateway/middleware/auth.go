package middleware

import (
	"context"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/novanexus/novanexus/internal/gateway/rpc"
	"github.com/novanexus/novanexus/pkg/auth"
	"github.com/novanexus/novanexus/pkg/errcode"
	pkgMiddleware "github.com/novanexus/novanexus/pkg/middleware"
)

// JWTAuth returns a Hertz middleware that validates JWT tokens.
func JWTAuth(tokenMgr *auth.TokenManager, userCli *rpc.UserClient) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) == 0 {
			pkgMiddleware.Error(ctx, c, errcode.Unauthorized, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(string(authHeader), " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			pkgMiddleware.Error(ctx, c, errcode.Unauthorized, "invalid authorization format")
			c.Abort()
			return
		}

		claims, err := tokenMgr.ParseToken(parts[1])
		if err != nil {
			pkgMiddleware.Error(ctx, c, errcode.TokenExpired, "invalid or expired token")
			c.Abort()
			return
		}

		// Store user info in context for downstream handlers
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next(ctx)
	}
}

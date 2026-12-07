package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

const authorizationPayloadKey = "authorization_payload"

func authenticatedUser(ctx *gin.Context) (*token.Payload, bool) {
	value, _ := ctx.Get(authorizationPayloadKey)
	payload, ok := value.(*token.Payload)
	return payload, ok && payload != nil
}

func authMiddleware(tokenMaker token.Maker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		raw, err := util.GetAccessToken(ctx)
		if err != nil || raw == "" {
			abortAuthorization(ctx, http.StatusUnauthorized, "unauthenticated", "nevažeća autentifikacija")
			return
		}
		payload, err := tokenMaker.VerifyToken(raw, token.Access)
		if err != nil {
			abortAuthorization(ctx, http.StatusUnauthorized, "unauthenticated", "nevažeća autentifikacija")
			return
		}
		ctx.Set(authorizationPayloadKey, payload)
		ctx.Next()
	}
}

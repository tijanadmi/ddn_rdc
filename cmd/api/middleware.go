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
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
			return
		}
		payload, err := tokenMaker.VerifyToken(raw, token.Access)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
			return
		}
		ctx.Set(authorizationPayloadKey, payload)
		ctx.Next()
	}
}

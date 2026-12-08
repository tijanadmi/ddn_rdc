package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/token"
)

func (server *Server) renewAccessToken(ctx *gin.Context) {
	raw, err := ctx.Cookie("refresh_token")
	if err != nil || raw == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
		return
	}
	payload, err := server.tokenMaker.VerifyToken(raw, token.Refresh)
	if err != nil {
		server.clearAuthCookies(ctx)
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
		return
	}

	user, err := server.store.GetAuthUserByID(ctx.Request.Context(), payload.IDUser)
	if rejectedUser(err) {
		server.clearAuthCookies(ctx)
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
		return
	}
	if err != nil {
		authInfrastructureError(ctx, "refresh user lookup")
		return
	}
	_, access, err := server.issueAuthCookies(ctx, user)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "neuspešno izdavanje tokena"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Tokens refreshed", "access_token_expires_at": access.ExpiredAt})
}

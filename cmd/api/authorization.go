package api

import (
	"context"
	"database/sql/driver"
	"errors"
	"log"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/models"
)

// authorizeUser loads current central rights for an operation behind authMiddleware.
// An empty requiredRole checks only the central account. Business profile checks
// belong to the operation and can use the returned central ID.
func (server *Server) authorizeUser(ctx *gin.Context, requiredRole string) (*models.AuthUser, bool) {
	payload, ok := authenticatedUser(ctx)
	if !ok || payload.IDUser <= 0 {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
		return nil, false
	}

	user, err := server.store.GetAuthUserByID(ctx.Request.Context(), payload.IDUser)
	if rejectedUser(err) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
		return nil, false
	}
	if authorizationStoreUnavailable(err) {
		authInfrastructureError(ctx, "authorization user lookup")
		ctx.Abort()
		return nil, false
	}
	if err != nil || user == nil || user.IDUser != payload.IDUser {
		log.Print("authorization central user lookup failed")
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "neuspešna provera ovlašćenja"})
		return nil, false
	}

	if requiredRole == "" {
		return user, true
	}
	for _, role := range user.Roles {
		if role.Code == requiredRole {
			return user, true
		}
	}
	ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "nedovoljna ovlašćenja"})
	return nil, false
}

func authorizationStoreUnavailable(err error) bool {
	var connectionError *net.OpError
	return errors.Is(err, driver.ErrBadConn) || errors.Is(err, context.DeadlineExceeded) || errors.As(err, &connectionError)
}

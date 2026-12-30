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
		abortAuthorization(ctx, http.StatusUnauthorized, "unauthenticated", "nevažeća autentifikacija")
		return nil, false
	}

	user, err := server.store.GetAuthUserByID(ctx.Request.Context(), payload.IDUser)
	if stopCanceledPreparationRead(ctx) {
		return nil, false
	}
	if rejectedUser(err) {
		abortAuthorization(ctx, http.StatusUnauthorized, "unauthenticated", "nevažeća autentifikacija")
		return nil, false
	}
	if authorizationStoreUnavailable(err) {
		abortAuthorizationUnavailable(ctx, "authorization user lookup")
		ctx.Abort()
		return nil, false
	}
	if err != nil || user == nil || user.IDUser != payload.IDUser {
		log.Print("authorization central user lookup failed")
		abortAuthorization(ctx, http.StatusInternalServerError, "internal_error", "neuspešna provera ovlašćenja")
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
	abortAuthorization(ctx, http.StatusForbidden, "preparation_forbidden", "nedovoljna ovlašćenja")
	return nil, false
}

func preparationSaveAuthorizationCodes(ctx *gin.Context) bool {
	return ctx.FullPath() == preparationSavePath && ctx.Request.Method == http.MethodPost ||
		(ctx.FullPath() == preparationEventTypesPath || ctx.FullPath() == preparationHistoryPath || ctx.FullPath() == preparationHistoryValuesPath || ctx.FullPath() == monthlyHistoryPath || ctx.FullPath() == monthlyHistoryValuesPath) && ctx.Request.Method == http.MethodGet
}

func abortAuthorization(ctx *gin.Context, status int, code, legacyMessage string) {
	if preparationSaveAuthorizationCodes(ctx) {
		ctx.AbortWithStatusJSON(status, gin.H{"code": code})
		return
	}
	ctx.AbortWithStatusJSON(status, gin.H{"error": legacyMessage})
}

func abortAuthorizationUnavailable(ctx *gin.Context, operation string) {
	if preparationSaveAuthorizationCodes(ctx) {
		abortAuthorization(ctx, http.StatusServiceUnavailable, "service_unavailable", "")
		return
	}
	authInfrastructureError(ctx, operation)
}

func authorizationStoreUnavailable(err error) bool {
	var connectionError *net.OpError
	return errors.Is(err, driver.ErrBadConn) || errors.Is(err, context.DeadlineExceeded) || errors.As(err, &connectionError)
}

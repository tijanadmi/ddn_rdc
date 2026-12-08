package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

// authorizePGIMonthlyPreparation is called behind authMiddleware.
func (server *Server) authorizePGIMonthlyPreparation(ctx *gin.Context) (*models.PGIMonthlyAuthorization, bool) {
	user, ok := server.authorizeUser(ctx, "PGI")
	if !ok {
		return nil, false
	}

	profile, err := server.store.GetPGIMonthlyAuthorization(ctx.Request.Context(), user.IDUser)
	if stopCanceledPreparationRead(ctx) {
		return nil, false
	}
	switch {
	case errors.Is(err, repository.ErrNoPGIMonthlyProfile):
		abortAuthorization(ctx, http.StatusForbidden, "preparation_forbidden", "nedovoljna ovlašćenja za mesečnu pripremu")
	case errors.Is(err, repository.ErrAmbiguousPGIMonthlyProfile):
		abortAuthorization(ctx, http.StatusConflict, "ambiguous_profile", "više odgovarajućih profila za mesečnu pripremu")
	case authorizationStoreUnavailable(err):
		abortAuthorizationUnavailable(ctx, "PGI monthly authorization lookup")
		ctx.Abort()
	case err != nil || profile == nil || profile.IDUser != user.IDUser:
		log.Print("PGI monthly authorization lookup failed")
		abortAuthorization(ctx, http.StatusInternalServerError, "internal_error", "neuspešna provera ovlašćenja")
	default:
		return profile, true
	}
	return nil, false
}

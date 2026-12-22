package api

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const (
	preparationSavePath         = "/mesecni/priprema/izmene"
	preparationEventTypesPath   = "/mesecni/priprema/vrste-dogadjaja"
	maxPreparationSaveBodyBytes = 20 * 1024 * 1024
)

type preparationSaveErrorResponse struct {
	Code      repository.PreparationSaveErrorCode `json:"code"`
	Conflicts []models.PreparationSaveConflict    `json:"konflikti,omitempty"`
}

func (server *Server) savePiMMPreparation(ctx *gin.Context) {
	user, ok := authenticatedUser(ctx)
	if !ok || user.IDUser <= 0 {
		abortAuthorization(ctx, http.StatusUnauthorized, "unauthenticated", "")
		return
	}
	mediaType, params, err := mime.ParseMediaType(ctx.GetHeader("Content-Type"))
	charset, hasCharset := params["charset"]
	if err != nil || mediaType != "application/json" || (hasCharset && !strings.EqualFold(charset, "utf-8")) || ctx.Request.URL.RawQuery != "" {
		invalidPreparationLockRequest(ctx)
		return
	}
	if ctx.Request.ContentLength > maxPreparationSaveBodyBytes {
		ctx.JSON(http.StatusRequestEntityTooLarge, gin.H{"code": "payload_too_large"})
		return
	}
	body := http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxPreparationSaveBodyBytes)
	defer body.Close()
	raw, err := io.ReadAll(body)
	var sizeError *http.MaxBytesError
	if errors.As(err, &sizeError) {
		ctx.JSON(http.StatusRequestEntityTooLarge, gin.H{"code": "payload_too_large"})
		return
	}
	if err != nil {
		invalidPreparationLockRequest(ctx)
		return
	}
	batch, err := decodePreparationSaveBatch(raw)
	if err != nil {
		invalidPreparationLockRequest(ctx)
		return
	}
	expected, ok := expectedPreparationIdentity(ctx)
	if !ok {
		return
	}
	if expected.IDUser != user.IDUser {
		rejectPreparationIdentity(ctx)
		return
	}
	requestContext := repository.WithPreparationIdentity(ctx.Request.Context(), expected)
	result, err := server.store.SavePiMMPreparation(requestContext, user.IDUser, batch)
	if err != nil {
		respondPreparationSaveError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func (server *Server) listPiMMPreparationEventTypes(ctx *gin.Context) {
	query, err := url.ParseQuery(ctx.Request.URL.RawQuery)
	tipd := preparationQueryInt(query, "tipd", 3)
	if err != nil || len(query) != 1 || tipd == 0 {
		invalidPreparationLockRequest(ctx)
		return
	}
	if _, ok := server.authorizeBoundPreparation(ctx); !ok {
		return
	}
	types, err := server.store.ListPiMMPreparationEventTypes(ctx.Request.Context(), tipd)
	if stopCanceledPreparationRead(ctx) {
		return
	}
	if err != nil {
		respondPreparationSaveError(ctx, err)
		return
	}
	if types == nil {
		types = []models.PreparationEventType{}
	}
	ctx.JSON(http.StatusOK, gin.H{"tipd": tipd, "vrste": types})
}

func respondPreparationSaveError(ctx *gin.Context, err error) {
	if errors.Is(err, repository.ErrPreparationIdentityMismatch) {
		rejectPreparationIdentity(ctx)
		return
	}
	status := http.StatusInternalServerError
	response := preparationSaveErrorResponse{Code: repository.PreparationSaveInternal}
	var failure *repository.PreparationSaveError
	if errors.As(err, &failure) && failure != nil {
		switch failure.Code {
		case repository.PreparationSaveInvalidRequest, repository.PreparationSaveInvalidValue:
			status, response.Code = http.StatusBadRequest, failure.Code
		case repository.PreparationSaveInactiveUser:
			status, response.Code = http.StatusUnauthorized, failure.Code
		case repository.PreparationSaveForbidden, repository.PreparationSaveFieldForbidden:
			status, response.Code = http.StatusForbidden, failure.Code
		case repository.PreparationSaveAmbiguous, repository.PreparationSaveInvalidLock,
			repository.PreparationSaveBusy, repository.PreparationSaveInvalidTarget:
			status, response.Code = http.StatusConflict, failure.Code
		case repository.PreparationSaveOriginalConflict:
			status, response.Code = http.StatusConflict, failure.Code
			if failure.Conflict != nil {
				response.Conflicts = []models.PreparationSaveConflict{*failure.Conflict}
			}
		case repository.PreparationSaveUnavailable:
			status, response.Code = http.StatusServiceUnavailable, failure.Code
		case repository.PreparationSaveCommitFailed:
			if failure.Temporary {
				status = http.StatusServiceUnavailable
			}
			ctx.JSON(status, gin.H{"code": failure.Code, "ishod": "unknown", "idOperacije": failure.OperationID})
			return
		case repository.PreparationSaveCanceled:
			// Same public mapping as the lock handlers, if a response can be sent.
			status, response.Code = http.StatusInternalServerError, repository.PreparationSaveInternal
		}
	}
	ctx.JSON(status, response)
}

package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const preparationIdentityHeader = "X-PGI-Preparation-Identity"

func expectedPreparationIdentity(ctx *gin.Context) (repository.PreparationIdentity, bool) {
	values := ctx.Request.Header.Values(preparationIdentityHeader)
	if len(values) != 1 {
		invalidPreparationLockRequest(ctx)
		return repository.PreparationIdentity{}, false
	}
	parts := strings.Split(values[0], ":")
	if len(parts) != 3 {
		invalidPreparationLockRequest(ctx)
		return repository.PreparationIdentity{}, false
	}
	var ids [3]int64
	for i, part := range parts {
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil || id <= 0 || id > repository.MaxPreparationIdentityID || strconv.FormatInt(id, 10) != part {
			invalidPreparationLockRequest(ctx)
			return repository.PreparationIdentity{}, false
		}
		ids[i] = id
	}
	return repository.PreparationIdentity{IDUser: ids[0], IDKor: ids[1], IDSKom: ids[2]}, true
}

func rejectPreparationIdentity(ctx *gin.Context) {
	ctx.JSON(http.StatusConflict, gin.H{"code": repository.PreparationIdentityMismatchCode})
}

func (server *Server) authorizeBoundPreparation(ctx *gin.Context) (*models.PGIMonthlyAuthorization, bool) {
	profile, ok := server.authorizePGIMonthlyPreparation(ctx)
	if !ok {
		return nil, false
	}
	expected, ok := expectedPreparationIdentity(ctx)
	if !ok {
		return nil, false
	}
	if !expected.Matches(*profile) {
		rejectPreparationIdentity(ctx)
		return nil, false
	}
	if ctx.Request.Method != http.MethodGet {
		ctx.Request = ctx.Request.WithContext(repository.WithPreparationIdentity(ctx.Request.Context(), expected))
	}
	return profile, true
}

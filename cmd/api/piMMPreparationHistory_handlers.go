package api

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const preparationHistoryPath = "/mesecni/priprema/istorija"
const preparationHistoryValuesPath = preparationHistoryPath + "/vrednosti"

type preparationHistoryPageCursor struct {
	Target   models.PreparationHistoryTarget
	Boundary models.PreparationHistoryCursor
}

func encodePreparationHistoryCursor(target models.PreparationHistoryTarget, cursor models.PreparationHistoryCursor) string {
	raw, _ := json.Marshal(preparationHistoryPageCursor{Target: target, Boundary: cursor})
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodePreparationHistoryCursor(value string, target models.PreparationHistoryTarget) (*models.PreparationHistoryCursor, bool) {
	if len(value) > 1024 {
		return nil, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	var cursor preparationHistoryPageCursor
	if err != nil || json.Unmarshal(raw, &cursor) != nil || cursor.Target != target ||
		value != encodePreparationHistoryCursor(target, cursor.Boundary) {
		return nil, false
	}
	return &cursor.Boundary, true
}

func preparationHistoryQuery(ctx *gin.Context, detail bool) (models.PreparationHistoryTarget, string, bool) {
	var target models.PreparationHistoryTarget
	query, err := url.ParseQuery(ctx.Request.URL.RawQuery)
	if err != nil {
		return target, "", false
	}
	for key, values := range query {
		if len(values) != 1 || values[0] == "" {
			return target, "", false
		}
		switch key {
		case "datizv", "tipd", "id1", "obuhvat", "idPiDd":
		case "cursor":
			if detail {
				return target, "", false
			}
		case "idIstorije":
			if !detail {
				return target, "", false
			}
		default:
			return target, "", false
		}
	}
	target.Key = models.PreparationEventKey{Datizv: query.Get("datizv"), Tipd: preparationQueryInt(query, "tipd", 4), ID1: query.Get("id1")}
	target.ItemID = query.Get("idPiDd")
	scope := query.Get("obuhvat")
	if target.Key.Datizv == "" || target.Key.Tipd == 0 || target.Key.ID1 == "" ||
		(scope != "dogadjaj" && scope != "stavka") ||
		(scope == "stavka") != (target.ItemID != "") ||
		(target.Key.Tipd == 4 && scope == "stavka") {
		return target, "", false
	}
	if detail {
		id := query.Get("idIstorije")
		return target, id, id != ""
	}
	return target, query.Get("cursor"), true
}

func (server *Server) listPreparationHistory(ctx *gin.Context) {
	if _, ok := server.authorizeBoundPreparation(ctx); !ok {
		return
	}
	target, encoded, ok := preparationHistoryQuery(ctx, false)
	if !ok {
		invalidPreparationLockRequest(ctx)
		return
	}
	var cursor *models.PreparationHistoryCursor
	if encoded != "" {
		if cursor, ok = decodePreparationHistoryCursor(encoded, target); !ok {
			invalidPreparationLockRequest(ctx)
			return
		}
	}
	page, err := server.store.ListPreparationHistory(ctx.Request.Context(), target, cursor)
	if stopCanceledPreparationRead(ctx) {
		return
	}
	if err != nil {
		respondPreparationHistoryError(ctx, err)
		return
	}
	var next *string
	if page.Next != nil {
		encoded := encodePreparationHistoryCursor(target, *page.Next)
		next = &encoded
	}
	if page.Operations == nil {
		page.Operations = []models.PreparationHistoryOperation{}
	}
	ctx.JSON(http.StatusOK, gin.H{"operacije": page.Operations, "sledeciKursor": next})
}

func (server *Server) getPreparationHistoryValues(ctx *gin.Context) {
	if _, ok := server.authorizeBoundPreparation(ctx); !ok {
		return
	}
	target, id, ok := preparationHistoryQuery(ctx, true)
	if !ok {
		invalidPreparationLockRequest(ctx)
		return
	}
	values, err := server.store.GetPreparationHistoryValues(ctx.Request.Context(), target, id)
	if stopCanceledPreparationRead(ctx) {
		return
	}
	if err != nil {
		respondPreparationHistoryError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, values)
}

func respondPreparationHistoryError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrInvalidPreparationHistory):
		invalidPreparationLockRequest(ctx)
	case errors.Is(err, repository.ErrPreparationHistoryNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"code": "history_not_found"})
	case authorizationStoreUnavailable(err):
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"code": "service_unavailable"})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": "internal_error"})
	}
}

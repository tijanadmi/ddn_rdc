package api

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/internal/historytiming"
	"github.com/tijanadmi/ddn_rdc/models"
)

const monthlyHistoryPath = "/mesecni/istorija"
const monthlyHistoryValuesPath = monthlyHistoryPath + "/vrednosti"

type reportCursor struct {
	Filter models.MonthlyHistoryFilter
	Key    models.MonthlyHistoryKey
}

func (c reportCursor) encode() string {
	raw, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(raw)
}

type reportRequest struct {
	filter models.MonthlyHistoryFilter
	after  *models.MonthlyHistoryKey
	detail models.MonthlyHistoryDetail
}

func (q *reportRequest) parse(raw string, detail bool) bool {
	v, err := url.ParseQuery(raw)
	if err != nil {
		return false
	}
	for k, a := range v {
		if len(a) != 1 || a[0] == "" {
			return false
		}
		switch k {
		case "year", "month", "tipd", "komisija":
		case "cursor":
			if detail {
				return false
			}
		case "datizv", "eventTipd", "id1", "obuhvat", "idPiDd", "idIstorije":
			if !detail {
				return false
			}
		default:
			return false
		}
	}
	number := func(k string) int {
		s := v.Get(k)
		n, e := strconv.Atoi(s)
		if e != nil || strconv.Itoa(n) != s {
			return -1
		}
		return n
	}
	f := models.MonthlyHistoryFilter{Year: number("year"), Month: number("month"), Commission: number("komisija"), Tipd: number("tipd")}
	q.filter = f
	if !f.Valid() {
		return false
	}
	if detail {
		q.detail = models.MonthlyHistoryDetail{Key: models.MonthlyHistoryKey{Datizv: v.Get("datizv"), Tipd: number("eventTipd"), ID1: v.Get("id1")}, ItemID: v.Get("idPiDd"), ID: v.Get("idIstorije")}
		scope := v.Get("obuhvat")
		return (scope == "stavka" || scope == "dogadjaj") && (scope == "stavka") == (q.detail.ItemID != "") && f.Allows(q.detail)
	}
	if s := v.Get("cursor"); s != "" {
		if len(s) > 1024 {
			return false
		}
		b, e := base64.RawURLEncoding.DecodeString(s)
		var c reportCursor
		if e != nil || json.Unmarshal(b, &c) != nil || c.Filter != f || !f.Contains(c.Key) || c.encode() != s {
			return false
		}
		q.after = &c.Key
	}
	return true
}

func (server *Server) monthlyHistory(detail bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		trace := historytiming.From(ctx.Request.Context())
		trace.Mark("jwt")
		_, ok := server.authorizeBoundPreparation(ctx)
		trace.Mark("auth_identity")
		if !ok {
			return
		}
		var q reportRequest
		if !q.parse(ctx.Request.URL.RawQuery, detail) {
			invalidPreparationLockRequest(ctx)
			return
		}
		trace.Mark("params")
		var data any
		var err error
		if detail {
			data, err = server.store.GetMonthlyHistoryReportValues(ctx.Request.Context(), q.filter, q.detail)
		} else {
			var page models.MonthlyHistoryPage
			page, err = server.store.ListMonthlyHistoryReport(ctx.Request.Context(), q.filter, q.after)
			trace.Mark("list_return")
			var next *string
			if page.Next != nil {
				s := reportCursor{q.filter, *page.Next}.encode()
				next = &s
			}
			if page.Events == nil {
				page.Events = []models.MonthlyHistoryEvent{}
			}
			data = struct {
				models.MonthlyHistoryPage
				Period     gin.H   `json:"period"`
				Commission int     `json:"komisija"`
				Tipd       int     `json:"tipd"`
				PageSize   int     `json:"pageSize"`
				Next       *string `json:"nextCursor"`
			}{page, gin.H{"month": q.filter.Month, "year": q.filter.Year}, q.filter.Commission, q.filter.Tipd, models.MonthlyHistoryPageSize, next}
		}
		if detail {
			trace.Mark("detail_return")
		} else {
			trace.Mark("prepare")
		}
		if stopCanceledPreparationRead(ctx) {
			return
		}
		if err != nil {
			respondPreparationHistoryError(ctx, err)
			return
		}
		if trace != nil {
			original := ctx.Writer
			ctx.Writer = historyWriter{original, trace}
			defer func() { ctx.Writer = original }()
			trace.Mark("before_json")
		}
		ctx.JSON(200, data)
	}
}

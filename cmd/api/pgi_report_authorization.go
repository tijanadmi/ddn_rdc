package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	reportIdentityHeader = "X-PGI-Report-Identity"
	monthlyReportPDFPath = "/reports/pi-mm/pdf"
)

// Report access requires the current central PGI role, independently of
// commission membership and the monthly preparation profile.
func (server *Server) authorizePGIMonthlyReport() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user, ok := server.authorizeUser(ctx, "PGI")
		if !ok {
			ctx.Abort()
			return
		}

		values := ctx.Request.Header.Values(reportIdentityHeader)
		// Direct PDF navigation uses the authenticated account. When the PGI
		// client supplies a binding, validate its canonical format and match.
		if ctx.FullPath() == monthlyReportPDFPath && len(values) != 0 {
			if len(values) != 1 || !validReportIdentity(values[0]) {
				ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"code": "invalid_report_identity"})
				return
			}
		}
		if len(values) != 0 {
			if len(values) != 1 || values[0] != strconv.FormatInt(user.IDUser, 10) {
				ctx.AbortWithStatusJSON(http.StatusConflict, gin.H{"code": "report_identity_mismatch"})
				return
			}
			ctx.Header(reportIdentityHeader, strconv.FormatInt(user.IDUser, 10))
		}
		ctx.Next()
	}
}

func validReportIdentity(value string) bool {
	id, err := strconv.ParseInt(value, 10, 64)
	return err == nil && id > 0 && strconv.FormatInt(id, 10) == value
}

package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const reportIdentityHeader = "X-PGI-Report-Identity"

// Report access requires the current central PGI role, independently of
// commission membership and the monthly preparation profile.
func (server *Server) authorizePGIMonthlyReport() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user, ok := server.authorizeUser(ctx, "PGI")
		if !ok {
			ctx.Abort()
			return
		}

		// A direct PDF URL is authorized by its current cookie. A client
		// supplying an expected identity must match the verified account.
		if values := ctx.Request.Header.Values(reportIdentityHeader); len(values) != 0 {
			if len(values) != 1 || values[0] != strconv.FormatInt(user.IDUser, 10) {
				ctx.AbortWithStatusJSON(http.StatusConflict, gin.H{"code": "report_identity_mismatch"})
				return
			}
			ctx.Header(reportIdentityHeader, strconv.FormatInt(user.IDUser, 10))
		}
		ctx.Next()
	}
}

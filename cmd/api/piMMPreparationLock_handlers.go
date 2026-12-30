package api

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const preparationLockPath = "/mesecni/priprema/lock"

const (
	maxLockURLDecodeLayers = 8
	maxEncodedLockURLBytes = 16 * 1024
)

var lockURLEscape = regexp.MustCompile(`%[0-9a-fA-F]{2}`)

func isCanonicalProtectedPreparationPath(requestPath string) bool {
	switch requestPath {
	case preparationLockPath, preparationLockPath + "/heartbeat", preparationLockPath + "/release", preparationSavePath, preparationEventTypesPath, preparationHistoryPath, preparationHistoryValuesPath, monthlyHistoryPath, monthlyHistoryValuesPath:
		return true
	default:
		return false
	}
}

// Inspect successive spellings without modifying the request. Decode valid
// triplets independently so an invalid escape cannot hide a later encoded key.
func suspiciousLockURL(value string, matches func(string) bool) bool {
	for layer := 0; ; layer++ {
		if matches(value) {
			return true
		}
		if !lockURLEscape.MatchString(value) {
			return false
		}
		if layer == maxLockURLDecodeLayers || len(value) > maxEncodedLockURLBytes {
			return true
		}
		value = lockURLEscape.ReplaceAllStringFunc(value, func(escape string) string {
			decoded, _ := url.PathUnescape(escape)
			return decoded
		})
	}
}

func resemblesProtectedPreparationPath(value string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(value, `\`, "/"))
	clean := path.Clean(normalized)
	for _, prefix := range []string{preparationLockPath, preparationSavePath, preparationEventTypesPath, preparationHistoryPath, preparationHistoryValuesPath, monthlyHistoryPath, monthlyHistoryValuesPath} {
		if strings.HasPrefix(normalized, prefix) || strings.HasPrefix(clean, prefix) {
			return true
		}
	}
	return false
}

func containsLockTokenQuery(value string) bool {
	for _, parameter := range strings.FieldsFunc(value, func(r rune) bool { return r == '&' || r == ';' }) {
		name, _, _ := strings.Cut(parameter, "=")
		if strings.EqualFold(strings.TrimSpace(name), "lockToken") {
			return true
		}
	}
	return false
}

func rejectPreparationLockURL(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(gin.H{"code": code})
}

// Screen requests before Gin can log them, recover a panic or redirect using
// the original URL. net/http parses RequestURI into Path, RawPath and RawQuery.
// EscapedPath uses the original escaping when available. Only the literal
// canonical spelling is routed, even if decoding would recover a valid route.
func protectPreparationRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isCanonicalProtectedPreparationPath(r.URL.Path) && r.URL.EscapedPath() == r.URL.Path {
			w.Header().Set("Cache-Control", "no-store")
			next.ServeHTTP(w, r)
			return
		}
		if suspiciousLockURL(r.URL.EscapedPath(), resemblesProtectedPreparationPath) {
			rejectPreparationLockURL(w, http.StatusBadRequest, string(repository.PreparationInvalidInput))
			return
		}
		if suspiciousLockURL(r.URL.RawQuery, containsLockTokenQuery) {
			rejectPreparationLockURL(w, http.StatusNotFound, "not_found")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func preparationRecovery() gin.HandlerFunc {
	recoverRequest := gin.Recovery()
	recoverLock := gin.CustomRecoveryWithWriter(nil, func(ctx *gin.Context, _ any) {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": repository.PreparationInternal})
	})
	return func(ctx *gin.Context) {
		if isCanonicalProtectedPreparationPath(ctx.Request.URL.Path) {
			ctx.Writer.Header().Set("Cache-Control", "no-store")
			recoverLock(ctx)
			return
		}
		recoverRequest(ctx)
	}
}

func preparationAccessLogger() gin.HandlerFunc {
	access := gin.Logger()
	return func(ctx *gin.Context) {
		if !isCanonicalProtectedPreparationPath(ctx.Request.URL.Path) {
			access(ctx)
		}
	}
}

func validPreparationLockPeriod(period models.PreparationLockPeriod) bool {
	return period.Year >= 1 && period.Year <= 9999 && period.Month >= 1 && period.Month <= 12 &&
		(period.Year != 9999 || period.Month != 12)
}

func validHTTPPreparationLockToken(value string) bool {
	if len(value) != 32 {
		return false
	}
	var decoded [16]byte
	_, err := hex.Decode(decoded[:], []byte(value))
	return err == nil
}

func invalidPreparationLockRequest(ctx *gin.Context) {
	ctx.JSON(http.StatusBadRequest, gin.H{"code": repository.PreparationInvalidInput})
}

func readPreparationLockBody(ctx *gin.Context, needsToken bool) (models.PreparationLockPeriod, string, bool) {
	var period models.PreparationLockPeriod
	var lockToken string
	contentType, _, err := mime.ParseMediaType(ctx.GetHeader("Content-Type"))
	if err != nil || contentType != "application/json" || ctx.Request.URL.RawQuery != "" {
		return period, "", false
	}
	body := http.MaxBytesReader(ctx.Writer, ctx.Request.Body, 4096)
	defer body.Close()
	decoder := json.NewDecoder(body)
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return period, "", false
	}
	seen := make(map[string]bool, 3)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return period, "", false
		}
		name, ok := key.(string)
		if !ok || seen[name] {
			return period, "", false
		}
		seen[name] = true
		switch name {
		case "year":
			err = decoder.Decode(&period.Year)
		case "month":
			err = decoder.Decode(&period.Month)
		case "lockToken":
			if !needsToken {
				return period, "", false
			}
			err = decoder.Decode(&lockToken)
		default:
			return period, "", false
		}
		if err != nil {
			return period, "", false
		}
	}
	end, err := decoder.Token()
	if err != nil || end != json.Delim('}') {
		return period, "", false
	}
	if _, err := decoder.Token(); err != io.EOF {
		return period, "", false
	}
	return period, lockToken, validPreparationLockPeriod(period) && (!needsToken || validHTTPPreparationLockToken(lockToken))
}

func respondPreparationLockError(ctx *gin.Context, err error) {
	if errors.Is(err, repository.ErrPreparationIdentityMismatch) {
		rejectPreparationIdentity(ctx)
		return
	}
	status, code := http.StatusInternalServerError, repository.PreparationInternal
	var lockErr *repository.PreparationLockError
	if errors.As(err, &lockErr) && lockErr != nil {
		switch lockErr.Code {
		case repository.PreparationInvalidInput:
			status, code = http.StatusBadRequest, lockErr.Code
		case repository.PreparationForbidden:
			status, code = http.StatusForbidden, lockErr.Code
		case repository.PreparationLockOccupied, repository.PreparationLockInvalid, repository.PreparationAmbiguous, repository.PreparationLockBusy:
			status, code = http.StatusConflict, lockErr.Code
		case repository.PreparationUnavailable:
			status, code = http.StatusServiceUnavailable, lockErr.Code
		case repository.PreparationCommitFailed:
			code = lockErr.Code
			if lockErr.Temporary {
				status = http.StatusServiceUnavailable
			}
		}
	} else if authorizationStoreUnavailable(err) {
		status, code = http.StatusServiceUnavailable, repository.PreparationUnavailable
	}
	ctx.JSON(status, gin.H{"code": code})
}

func (server *Server) getPiMMPreparationLock(ctx *gin.Context) {
	query, err := url.ParseQuery(ctx.Request.URL.RawQuery)
	period := models.PreparationLockPeriod{
		Year: preparationQueryInt(query, "year", 9999), Month: preparationQueryInt(query, "month", 12),
	}
	if err != nil || len(query) != 2 || !validPreparationLockPeriod(period) {
		invalidPreparationLockRequest(ctx)
		return
	}
	profile, ok := server.authorizeBoundPreparation(ctx)
	if !ok {
		return
	}
	status, err := server.store.GetPiMMPreparationLock(ctx.Request.Context(), period, *profile)
	if stopCanceledPreparationRead(ctx) {
		return
	}
	if err != nil {
		respondPreparationLockError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, status)
}

func (server *Server) acquirePiMMPreparationLock(ctx *gin.Context) {
	period, _, ok := readPreparationLockBody(ctx, false)
	if !ok {
		invalidPreparationLockRequest(ctx)
		return
	}
	profile, ok := server.authorizeBoundPreparation(ctx)
	if !ok {
		return
	}
	result, err := server.store.AcquirePiMMPreparationLock(ctx.Request.Context(), period, *profile)
	if err != nil {
		respondPreparationLockError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, result)
}

func (server *Server) heartbeatPiMMPreparationLock(ctx *gin.Context) {
	period, lockToken, ok := readPreparationLockBody(ctx, true)
	if !ok {
		invalidPreparationLockRequest(ctx)
		return
	}
	profile, ok := server.authorizeBoundPreparation(ctx)
	if !ok {
		return
	}
	status, err := server.store.HeartbeatPiMMPreparationLock(ctx.Request.Context(), period, *profile, lockToken)
	if err != nil {
		respondPreparationLockError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, status)
}

func (server *Server) releasePiMMPreparationLock(ctx *gin.Context) {
	period, lockToken, ok := readPreparationLockBody(ctx, true)
	if !ok {
		invalidPreparationLockRequest(ctx)
		return
	}
	user, ok := server.authorizeUser(ctx, "")
	if !ok {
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
	if err := server.store.ReleasePiMMPreparationLock(ctx.Request.Context(), period, user.IDUser, lockToken); err != nil {
		respondPreparationLockError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

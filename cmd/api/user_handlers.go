package api

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

type userResponse struct {
	IDUser   int64           `json:"user_id"`
	Username string          `json:"username"`
	FullName string          `json:"full_name"`
	Role     []string        `json:"user_role"`
	TISSifre []string        `json:"tis_sifre"`
	DDN      *models.DDNData `json:"ddn,omitempty"`
	TDN      *models.TDNData `json:"tdn,omitempty"`
	PGI      *models.PGIData `json:"pgi,omitempty"`
}

func newUserResponse(user *models.User) userResponse {
	return userResponse{
		IDUser: user.IDUser, Username: user.Username, FullName: user.FullName,
		Role: getRoleCodes(user.Roles), TISSifre: append([]string{}, user.TISSifre...),
		DDN: user.DDN, TDN: user.TDN, PGI: user.PGI,
	}
}

type loginUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginUserResponse struct {
	SessionID             uuid.UUID    `json:"session_id"`
	AccessToken           string       `json:"access_token"`
	AccessTokenExpiresAt  time.Time    `json:"access_token_expires_at"`
	RefreshToken          string       `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time    `json:"refresh_token_expires_at"`
	User                  userResponse `json:"user"`
}

func getRoleCodes(roles []models.Role) []string {
	var codes []string
	for _, role := range roles {
		codes = append(codes, role.Code)
	}
	return codes
}

func rejectedUser(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, repository.ErrInactiveUser) ||
		errors.Is(err, repository.ErrAmbiguousUser)
}

func authInfrastructureError(ctx *gin.Context, operation string) {
	log.Printf("authentication infrastructure failure during %s", operation)
	ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "servis trenutno nije dostupan"})
}

func (server *Server) loginUser(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	var req loginUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "neispravan zahtev za prijavu"})
		return
	}

	err := server.authenticateLDAP(util.LDAPConfig{
		Servers: server.config.LDAPServers,
		Port:    server.config.LDAPPort,
		Domain:  server.config.LDAPDomain,
		Timeout: 5 * time.Second,
	}, req.Username, req.Password)
	if errors.Is(err, util.ErrInvalidCredentials) {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "neuspešna prijava"})
		return
	}
	if err != nil {
		authInfrastructureError(ctx, "LDAP bind")
		return
	}

	user, err := server.store.GetUserByUsername(ctx.Request.Context(), req.Username)
	if rejectedUser(err) {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "neuspešna prijava"})
		return
	}
	if err != nil {
		authInfrastructureError(ctx, "central user profile lookup")
		return
	}

	accessToken, payload, err := server.issueAuthCookies(ctx, &user.AuthUser)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "neuspešno izdavanje tokena"})
		return
	}
	ctx.JSON(http.StatusOK, loginUserResponse{
		AccessToken:          accessToken,
		AccessTokenExpiresAt: payload.ExpiredAt,
		User:                 newUserResponse(user),
	})
}

func logoutStatus(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	// net/http can discard malformed values. Only the cookie names matter here.
	for _, line := range ctx.Request.Header.Values("Cookie") {
		for _, field := range strings.Split(line, ";") {
			name, _, _ := strings.Cut(field, "=")
			switch strings.TrimSpace(name) {
			case "access_token", "refresh_token":
				ctx.JSON(http.StatusOK, gin.H{"status": "session_present"})
				return
			}
		}
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "signed_out"})
}

func (server *Server) logoutUser(ctx *gin.Context) {
	server.clearAuthCookies(ctx)
	ctx.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func (server *Server) GetUserByToken(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	payload, ok := authenticatedUser(ctx)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
		return
	}
	user, err := server.store.GetUserByID(ctx.Request.Context(), payload.IDUser)
	if rejectedUser(err) {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "nevažeća autentifikacija"})
		return
	}
	if err != nil {
		authInfrastructureError(ctx, "central user profile lookup")
		return
	}
	ctx.JSON(http.StatusOK, newUserResponse(user))
}

func (server *Server) issueAuthCookies(ctx *gin.Context, user *models.AuthUser) (string, *token.Payload, error) {
	roles := getRoleCodes(user.Roles)
	access, payload, err := server.tokenMaker.CreateToken(user.IDUser, user.Username, roles, token.Access, server.config.AccessTokenDuration)
	if err != nil {
		return "", nil, err
	}
	refresh, _, err := server.tokenMaker.CreateToken(user.IDUser, user.Username, roles, token.Refresh, server.config.RefreshTokenDuration)
	if err != nil {
		return "", nil, err
	}
	server.setAuthCookie(ctx, "access_token", access, int(server.config.AccessTokenDuration.Seconds()))
	server.setAuthCookie(ctx, "refresh_token", refresh, int(server.config.RefreshTokenDuration.Seconds()))
	return access, payload, nil
}

func (server *Server) setAuthCookie(ctx *gin.Context, name, value string, maxAge int) {
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name: name, Value: value, MaxAge: maxAge,
		Domain: server.config.FrontendDomain, Path: "/",
		Secure: server.config.SecureCookie, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func (server *Server) clearAuthCookies(ctx *gin.Context) {
	server.setAuthCookie(ctx, "access_token", "", -1)
	server.setAuthCookie(ctx, "refresh_token", "", -1)
}

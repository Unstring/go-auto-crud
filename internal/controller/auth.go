package controller

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-crud-api/internal/auth"
	"github.com/go-crud-api/internal/reqctx"
	"golang.org/x/crypto/bcrypt"
)
// AuthController handles /auth/* endpoints.
type AuthController struct {
	authDB  *auth.AuthDB
	jwt     *auth.JWTService
	responder *Responder
	minPasswordLength int
}

func NewAuthController(authDB *auth.AuthDB, jwt *auth.JWTService, responder *Responder, minPasswordLength int) *AuthController {
	return &AuthController{
		authDB:  authDB,
		jwt:     jwt,
		responder: responder,
		minPasswordLength: minPasswordLength,
	}
}

func (ac *AuthController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Route: /auth/{action}
	parts := splitPath(r.URL.Path)
	if len(parts) < 2 {
		ac.responder.Error(w, ErrRouteNotFound, r.URL.Path)
		return
	}
	action := parts[1]

	switch action {
	case "login":
		if r.Method == http.MethodPost {
			ac.login(w, r)
		} else {
			ac.responder.Error(w, ErrOperationNotSupported, r.Method)
		}
	case "logout":
		if r.Method == http.MethodPost {
			ac.logout(w, r)
		} else {
			ac.responder.Error(w, ErrOperationNotSupported, r.Method)
		}
	case "register":
		if r.Method == http.MethodPost {
			ac.register(w, r)
		} else {
			ac.responder.Error(w, ErrOperationNotSupported, r.Method)
		}
	case "me":
		if r.Method == http.MethodGet {
			ac.me(w, r)
		} else {
			ac.responder.Error(w, ErrOperationNotSupported, r.Method)
		}
	case "refresh":
		if r.Method == http.MethodPost {
			ac.refresh(w, r)
		} else {
			ac.responder.Error(w, ErrOperationNotSupported, r.Method)
		}
	default:
		ac.responder.Error(w, ErrRouteNotFound, r.URL.Path)
	}
}

// POST /auth/login
func (ac *AuthController) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Identifier == "" || req.Password == "" {
		ac.responder.Error(w, ErrHTTPMessageNotReadable, "")
		return
	}

	user, err := ac.authDB.GetUserByIdentifier(req.Identifier)
	if err != nil || user == nil {
		ac.responder.Error(w, ErrAuthenticationFailed, req.Identifier)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		ac.responder.Error(w, ErrAuthenticationFailed, req.Identifier)
		return
	}

	roles, err := ac.userRoles(user.ID)
	if err != nil {
		ac.responder.Error(w, ErrUnknown, err.Error())
		return
	}

	pair, refreshHash, err := ac.jwt.Issue(user, roles)
	if err != nil {
		ac.responder.Error(w, ErrUnknown, err.Error())
		return
	}

	ip := r.RemoteAddr
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ip = strings.SplitN(xff, ",", 2)[0]
	}
	_ = ac.authDB.StoreRefreshToken(user.ID, refreshHash,
		time.Now().Add(ac.jwt.RefreshTTL()), ip, r.Header.Get("User-Agent"))

	ac.responder.Success(w, pair)
}

// POST /auth/logout
func (ac *AuthController) logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.RefreshToken != "" {
		hash := auth.HashTokenPublic(req.RefreshToken)
		_ = ac.authDB.RevokeRefreshToken(hash)
	}

	// Also revoke all sessions for the authenticated user
	if claims := reqctx.GetClaims(r.Context()); claims != nil {
		_ = ac.authDB.RevokeAllUserTokens(claims.UserID)
	}

	ac.responder.Success(w, map[string]string{"message": "logged out"})
}

// POST /auth/register
func (ac *AuthController) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Identifier  string `json:"identifier"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Identifier == "" || req.Password == "" {
		ac.responder.Error(w, ErrHTTPMessageNotReadable, "")
		return
	}
	if len(req.Password) < ac.minPasswordLength {
		ac.responder.Error(w, ErrPasswordTooShort, "")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		ac.responder.Error(w, ErrUnknown, err.Error())
		return
	}

	id, err := ac.authDB.CreateUser(req.Identifier, string(hash), req.DisplayName)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") || strings.Contains(err.Error(), "UNIQUE") {
			ac.responder.Error(w, ErrUserAlreadyExists, req.Identifier)
			return
		}
		ac.responder.Error(w, ErrUnknown, err.Error())
		return
	}

	// Assign default 'user' role
	_ = ac.authDB.AssignRole(int(id), "user")

	ac.responder.Success(w, map[string]interface{}{"id": id, "identifier": req.Identifier})
}

// GET /auth/me
func (ac *AuthController) me(w http.ResponseWriter, r *http.Request) {
	claims := reqctx.GetClaims(r.Context())
	if claims == nil {
		ac.responder.Error(w, ErrAuthenticationRequired, "")
		return
	}
	ac.responder.Success(w, map[string]interface{}{
		"id":           claims.UserID,
		"identifier":   claims.Identifier,
		"display_name": claims.DisplayName,
		"roles":        claims.Roles,
	})
}

// POST /auth/refresh
func (ac *AuthController) refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		ac.responder.Error(w, ErrHTTPMessageNotReadable, "")
		return
	}

	hash := auth.HashTokenPublic(req.RefreshToken)
	userID, err := ac.authDB.ValidateRefreshToken(hash)
	if err != nil || userID == 0 {
		ac.responder.Error(w, ErrAuthenticationFailed, "invalid refresh token")
		return
	}

	user, err := ac.authDB.GetUserByID(userID)
	if err != nil || user == nil {
		ac.responder.Error(w, ErrAuthenticationFailed, "user not found")
		return
	}

	roles, _ := ac.userRoles(userID)
	pair, newHash, err := ac.jwt.Issue(user, roles)
	if err != nil {
		ac.responder.Error(w, ErrUnknown, err.Error())
		return
	}

	// Rotate: revoke old, store new
	_ = ac.authDB.RevokeRefreshToken(hash)
	ip := r.RemoteAddr
	_ = ac.authDB.StoreRefreshToken(userID, newHash,
		time.Now().Add(ac.jwt.RefreshTTL()), ip, r.Header.Get("User-Agent"))

	ac.responder.Success(w, pair)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (ac *AuthController) userRoles(userID int) ([]string, error) {
	return ac.authDB.GetUserRoles(userID)
}

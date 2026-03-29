package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims is the JWT payload.
type Claims struct {
	UserID      int      `json:"uid"`
	Identifier  string   `json:"sub"`
	DisplayName string   `json:"name"`
	Roles       []string `json:"roles"`
	jwt.RegisteredClaims
}

// TokenPair holds an access token and a refresh token.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // seconds
	TokenType    string `json:"token_type"`
}

// JWTService handles token creation and validation.
type JWTService struct {
	secret          []byte
	accessTTL       time.Duration
	refreshTTL      time.Duration
	issuer          string
}

func NewJWTService(secret string, accessTTLSeconds, refreshTTLSeconds int, issuer string) *JWTService {
	if accessTTLSeconds <= 0 {
		accessTTLSeconds = 3600 // 1 hour
	}
	if refreshTTLSeconds <= 0 {
		refreshTTLSeconds = 7 * 24 * 3600 // 7 days
	}
	return &JWTService{
		secret:     []byte(secret),
		accessTTL:  time.Duration(accessTTLSeconds) * time.Second,
		refreshTTL: time.Duration(refreshTTLSeconds) * time.Second,
		issuer:     issuer,
	}
}

// Issue creates an access + refresh token pair.
func (j *JWTService) Issue(user *User, roles []string) (*TokenPair, string, error) {
	now := time.Now()
	claims := Claims{
		UserID:      user.ID,
		Identifier:  user.Identifier,
		DisplayName: user.DisplayName,
		Roles:       roles,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.accessTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString(j.secret)
	if err != nil {
		return nil, "", fmt.Errorf("sign access token: %w", err)
	}

	// Refresh token: random 32 bytes, stored as SHA-256 hash in DB
	rawRefresh := make([]byte, 32)
	if _, err := rand.Read(rawRefresh); err != nil {
		return nil, "", fmt.Errorf("generate refresh token: %w", err)
	}
	refreshToken := hex.EncodeToString(rawRefresh)
	refreshHash := hashToken(refreshToken)

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int(j.accessTTL.Seconds()),
		TokenType:    "Bearer",
	}, refreshHash, nil
}

// Validate parses and validates an access token, returning the claims.
func (j *JWTService) Validate(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return j.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

// RefreshTTL returns the refresh token lifetime.
func (j *JWTService) RefreshTTL() time.Duration { return j.refreshTTL }

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// HashTokenPublic is the exported version for use outside the package.
func HashTokenPublic(token string) string { return hashToken(token) }

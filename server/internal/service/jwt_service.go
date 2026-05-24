package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/golang-jwt/jwt/v5"
)

const userContextKey = contextKey("userID")
const isAdminContextKey = contextKey("isAdmin")

type contextKey string

type JwtService interface {
	AuthMiddleware() func(http.Handler) http.Handler
	AdminMiddleware() func(http.Handler) http.Handler
	GenerateAuthToken(userID int64, isAdmin bool) (string, error)
	GenerateLoyaltyToken(userID int64, balance int64) (string, error)
	GetUserId(r *http.Request) (int64, error)
	GetIsAdmin(r *http.Request) (bool, error)
}

type jwtService struct {
	secret []byte
}

func NewJwtService(secret string) JwtService {
	return &jwtService{secret: []byte(secret)}
}

func (j *jwtService) AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorization := r.Header.Get("Authorization")
			if authorization == "" {
				util.RespondWithUnauthorizedError(w, "Отсутствует заголовок Authorization")
				return
			}

			parts := strings.Split(authorization, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				util.RespondWithUnauthorizedError(w, "Неверный формат заголовка Authorization")
				return
			}

			claims := jwt.MapClaims{}
			token, err := jwt.ParseWithClaims(parts[1], claims, func(token *jwt.Token) (any, error) { return j.secret, nil })
			if err != nil || !token.Valid {
				util.RespondWithUnauthorizedError(w, "Неверный или просроченный токен")
				return
			}

			userID, ok := claims["user_id"].(float64)
			if !ok {
				util.RespondWithUnauthorizedError(w, "Неверный или просроченный токен")
				return
			}
			isAdmin, ok := claims["is_admin"].(bool)
			if !ok {
				util.RespondWithUnauthorizedError(w, "Неверный или просроченный токен")
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, int64(userID))
			ctx = context.WithValue(ctx, isAdminContextKey, isAdmin)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func (j *jwtService) AdminMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			isAdmin, err := j.GetIsAdmin(r)
			if err != nil || !isAdmin {
				util.RespondWithForbiddenError(w, "Недостаточно прав")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (j *jwtService) GenerateAuthToken(userID int64, isAdmin bool) (string, error) {
	claims := jwt.MapClaims{"user_id": userID, "is_admin": isAdmin}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

func (j *jwtService) GenerateLoyaltyToken(userID int64, balance int64) (string, error) {
	claims := jwt.MapClaims{"user_id": userID, "balance": balance}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

func (j *jwtService) GetUserId(r *http.Request) (int64, error) {
	userID, ok := r.Context().Value(userContextKey).(int64)
	if !ok {
		return 0, fmt.Errorf("userID not found in context")
	}
	return userID, nil
}

func (j *jwtService) GetIsAdmin(r *http.Request) (bool, error) {
	isAdmin, ok := r.Context().Value(isAdminContextKey).(bool)
	if !ok {
		return false, fmt.Errorf("isAdmin not found in context")
	}
	return isAdmin, nil
}

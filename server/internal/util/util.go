package util

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Функции для формирования HTTP-ответов

func RespondWithInternalError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": "INTERNAL_ERROR", "message": "Внутренняя ошибка сервера"})
}

func RespondWithValidationError(w http.ResponseWriter, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": "VALIDATION_ERROR", "message": "Одна или несколько ошибок валидации", "details": details})
}

func RespondWithNotFoundError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": "NOT_FOUND", "message": message})
}

func RespondWithUnauthorizedError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": "UNAUTHORIZED", "message": message})
}

func RespondWithForbiddenError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": "FORBIDDEN", "message": message})
}

func RespondWithDocument(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

// Функции для работы со строками

func TrimString(s string) string {
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

func TrimStringPointer(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := TrimString(*s)
	return &trimmed
}

// Функции для работы с ошибками базы данных

func GetSQLState(err error) string {
	type checker interface {
		SQLState() string
	}
	ch, ok := err.(checker)
	if !ok {
		return ""
	}
	return ch.SQLState()
}

func IsUniqueViolation(err error) bool {
	return GetSQLState(err) == "23505"
}

func IsForeignKeyViolation(err error) bool {
	return GetSQLState(err) == "23503"
}

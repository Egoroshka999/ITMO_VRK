package handler

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/StrelaDevelop/Backend/internal/repository"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/go-chi/chi/v5"
)

type ListsHandler interface {
	Routes() chi.Router
}

type listsHandler struct {
	repo repository.ListsRepository
	jwt  service.JwtService
}

func NewListsHandler(repo repository.ListsRepository, jwt service.JwtService) ListsHandler {
	return &listsHandler{repo: repo, jwt: jwt}
}

func (h *listsHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.With(h.jwt.AuthMiddleware()).Get("/", h.handleGet)
	r.With(h.jwt.AuthMiddleware()).Post("/", h.handleCreate)
	r.With(h.jwt.AuthMiddleware()).Delete("/", h.handleDelete)

	return r
}

func (h *listsHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	list := query.Get("list")
	if list == "" {
		util.RespondWithValidationError(w, map[string]string{"list": "Параметр list обязателен"})
		return
	}

	user_id, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	products, err := h.repo.GetProducts(user_id, list)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, products)
}

func (h *listsHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ProductID *int64 `json:"product_id"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	if req.ProductID == nil {
		util.RespondWithValidationError(w, map[string]string{"product_id": "ID продукта не указан"})
		return
	}

	query := r.URL.Query()
	list := query.Get("list")
	if list == "" {
		util.RespondWithValidationError(w, map[string]string{"list": "Параметр list обязателен"})
		return
	}

	user_id, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	err = h.repo.Create(user_id, list, *req.ProductID)
	if util.IsForeignKeyViolation(err) {
		util.RespondWithNotFoundError(w, "Продукт с таким ID не найден")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]string{})
}

func (h *listsHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ProductID *int64 `json:"product_id"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	if req.ProductID == nil {
		util.RespondWithValidationError(w, map[string]string{"product_id": "ID продукта не указан"})
		return
	}

	query := r.URL.Query()
	list := query.Get("list")
	if list == "" {
		util.RespondWithValidationError(w, map[string]string{"list": "Параметр list обязателен"})
		return
	}

	user_id, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	err = h.repo.Delete(user_id, list, *req.ProductID)
	if err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Продукт с таким ID не найден в указанном списке")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]string{})
}

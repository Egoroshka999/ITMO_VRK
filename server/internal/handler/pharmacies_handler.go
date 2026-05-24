package handler

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/StrelaDevelop/Backend/internal/model"
	"github.com/StrelaDevelop/Backend/internal/repository"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/go-chi/chi/v5"
)

type PharmaciesHandler interface {
	Routes() chi.Router
}

type pharmaciesHandler struct {
	repo repository.PharmaciesRepository
	jwt  service.JwtService
}

func NewPharmaciesHandler(pharmaciesRepository repository.PharmaciesRepository, jwt service.JwtService) PharmaciesHandler {
	return &pharmaciesHandler{repo: pharmaciesRepository, jwt: jwt}
}

func (h *pharmaciesHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.handleGet)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Post("/", h.handleCreate)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Put("/", h.handleUpdate)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Delete("/", h.handleDelete)

	return r
}

func (h *pharmaciesHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	type response_entry struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		City    string `json:"city"`
		Address string `json:"address"`
	}

	pharmacies, err := h.repo.GetAll()
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	res := make([]response_entry, len(pharmacies))
	for i, pharmacy := range pharmacies {
		res[i] = response_entry{ID: pharmacy.ID, Name: pharmacy.Name, City: pharmacy.City, Address: pharmacy.Address}
	}

	util.RespondWithDocument(w, pharmacies)
}

func (h *pharmaciesHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Name    *string `json:"name"`
		City    *string `json:"city"`
		Address *string `json:"address"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Name, req.City, req.Address = util.TrimStringPointer(req.Name), util.TrimStringPointer(req.City), util.TrimStringPointer(req.Address)
	errors := util.ValidatePharmacyCreateFields(req.Name, req.City, req.Address)
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	pharmacy, err := h.repo.Create(&model.Pharmacy{Name: *req.Name, City: *req.City, Address: *req.Address})
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]int64{"id": pharmacy.ID})
}

func (h *pharmaciesHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ID      *int64  `json:"id"`
		Name    *string `json:"name"`
		City    *string `json:"city"`
		Address *string `json:"address"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Name, req.City, req.Address = util.TrimStringPointer(req.Name), util.TrimStringPointer(req.City), util.TrimStringPointer(req.Address)
	errors := util.ValidatePharmacyUpdateFields(req.ID, req.Name, req.City, req.Address)
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	err := h.repo.Update(&model.Pharmacy{ID: *req.ID, Name: *req.Name, City: *req.City, Address: *req.Address})
	if err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Аптека с таким ID не найдена")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]int64{"id": *req.ID})
}

func (h *pharmaciesHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ID *int64 `json:"id"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	if req.ID == nil {
		util.RespondWithValidationError(w, map[string]string{"id": "ID не указан"})
		return
	}

	err := h.repo.Delete(*req.ID)
	if err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Аптека с таким ID не найдена")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]int64{"id": *req.ID})
}

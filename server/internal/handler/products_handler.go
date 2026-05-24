package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"net/http"
	"strconv"

	"github.com/StrelaDevelop/Backend/internal/model"
	"github.com/StrelaDevelop/Backend/internal/repository"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/go-chi/chi/v5"
)

type ProductsHandler interface {
	Routes() chi.Router
}

type productsHandler struct {
	repo      repository.ProductsRepository
	repo_xref repository.ProductXrefsRepository
	jwt       service.JwtService
}

func NewProductsHandler(repo repository.ProductsRepository, repo_xref repository.ProductXrefsRepository, jwt service.JwtService) ProductsHandler {
	return &productsHandler{repo: repo, repo_xref: repo_xref, jwt: jwt}
}

func (h *productsHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.handleGet)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Post("/", h.handleCreate)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Put("/", h.handleUpdate)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Delete("/", h.handleDelete)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Post("/upsert", h.handleUpsert)

	return r
}

func (h *productsHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit, offset := 10, 0
	category := util.TrimString(query.Get("category"))
	search := util.TrimString(query.Get("search"))
	if s := query.Get("limit"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			limit = v
		} else {
			util.RespondWithValidationError(w, map[string]string{"limit": "Неверный формат параметра limit"})
			return
		}
	}
	if s := query.Get("offset"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			offset = v
		} else {
			util.RespondWithValidationError(w, map[string]string{"offset": "Неверный формат параметра offset"})
			return
		}
	}

	products, err := h.repo.GetAll(limit, offset, category, search)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, products)
}

func (h *productsHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Name                 *string `json:"name"`
		Description          *string `json:"description"`
		Category             *string `json:"category"`
		ImageURL             *string `json:"image_url"`
		RequiresPrescription *bool   `json:"requires_prescription"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Name, req.Description, req.Category, req.ImageURL = util.TrimStringPointer(req.Name), util.TrimStringPointer(req.Description), util.TrimStringPointer(req.Category), util.TrimStringPointer(req.ImageURL)
	errors := util.ValidateProductCreateFields(req.Name, req.Description, req.Category, req.ImageURL, req.RequiresPrescription)
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	product, err := h.repo.Create(&model.Product{Name: *req.Name, Description: *req.Description, Category: *req.Category, ImageURL: *req.ImageURL, RequiresPrescription: *req.RequiresPrescription})
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]int64{"id": product.ID})
}

func (h *productsHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ID                   *int64  `json:"id"`
		Name                 *string `json:"name"`
		Description          *string `json:"description"`
		Category             *string `json:"category"`
		ImageURL             *string `json:"image_url"`
		RequiresPrescription *bool   `json:"requires_prescription"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	errors := util.ValidateProductUpdateFields(req.ID, req.Name, req.Description, req.Category, req.ImageURL, req.RequiresPrescription)
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	err := h.repo.Update(&model.Product{ID: *req.ID, Name: *req.Name, Description: *req.Description, Category: *req.Category, ImageURL: *req.ImageURL, RequiresPrescription: *req.RequiresPrescription})
	if err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Продукт с таким ID не найден")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]int64{"id": *req.ID})
}

func (h *productsHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ID *int64 `json:"id"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	if req.ID == nil {
		util.RespondWithValidationError(w, map[string]string{"id": "ID продукта не указан"})
		return
	}

	err := h.repo.Delete(*req.ID)
	if err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Продукт с таким ID не найден")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]int64{"id": *req.ID})
}

func (h *productsHandler) handleUpsert(w http.ResponseWriter, r *http.Request) {
	// 0. Используемые структуры
	type request_entry_refs struct {
		RefKey   *string `json:"ref_key"`
		RefValue *string `json:"ref_value"`
	}
	type request_entry_product struct {
		Name                 *string `json:"name"`
		Description          *string `json:"description"`
		Category             *string `json:"category"`
		ImageURL             *string `json:"image_url"`
		RequiresPrescription *bool   `json:"requires_prescription"`
	}
	type request_entry struct {
		Refs    []request_entry_refs  `json:"refs"`
		Product request_entry_product `json:"product"`
	}
	type request []request_entry

	// 1. Декодирование тела запроса
	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	// 2. Валидация полей
	errors := make(map[string]string)
	for i, entry := range req {
		if len(entry.Refs) == 0 {
			errors[strconv.Itoa(i)+".refs"] = "Необходима хотя бы одна ссылка"
		}
		for j, ref := range entry.Refs {
			req[i].Refs[j].RefKey, req[i].Refs[j].RefValue = util.TrimStringPointer(ref.RefKey), util.TrimStringPointer(ref.RefValue)
			entry_errors := util.ValidateProductUpsertXrefs(i, j, ref.RefKey, ref.RefValue)
			maps.Copy(errors, entry_errors)
		}
		req[i].Product.Name, req[i].Product.Description, req[i].Product.Category, req[i].Product.ImageURL = util.TrimStringPointer(entry.Product.Name), util.TrimStringPointer(entry.Product.Description), util.TrimStringPointer(entry.Product.Category), util.TrimStringPointer(entry.Product.ImageURL)
		entry_errors := util.ValidateProductUpsertFields(i, entry.Product.Name, entry.Product.Description, entry.Product.Category, entry.Product.ImageURL, entry.Product.RequiresPrescription)
		maps.Copy(errors, entry_errors)
	}
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	// 3. Выполнение операции
	inserts, updates, xrefs := 0, 0, 0
	for i, entry := range req {
		// 3.1. Поиск существующих xref'ов
		found_xrefs := []*model.ProductXref{}
		missing_xrefs := []request_entry_refs{}
		for _, ref := range entry.Refs {
			xref, err := h.repo_xref.Get(*ref.RefKey, *ref.RefValue)
			if err != nil {
				util.RespondWithInternalError(w)
				log.Printf("%v\n", err)
				return
			}
			if xref == nil {
				missing_xrefs = append(missing_xrefs, ref)
			} else {
				found_xrefs = append(found_xrefs, xref)
			}
		}

		// 3.2. Валидация уникальности xref'ов
		id := int64(0)
		for _, xref := range found_xrefs {
			if id == 0 {
				id = xref.ProductID
			} else if id != xref.ProductID {
				util.RespondWithValidationError(w, map[string]string{strconv.Itoa(i) + ".refs": "Ссылки ссылаются на разные продукты"})
				return
			}
		}

		// 3.3. Создание или обновление продукта
		if id == 0 {
			product, err := h.repo.Create(&model.Product{Name: *entry.Product.Name, Description: *entry.Product.Description, Category: *entry.Product.Category, ImageURL: *entry.Product.ImageURL, RequiresPrescription: *entry.Product.RequiresPrescription})
			if err != nil {
				util.RespondWithInternalError(w)
				log.Printf("%v\n", err)
				return
			}
			inserts++
			id = product.ID
		} else {
			err := h.repo.Update(&model.Product{ID: id, Name: *entry.Product.Name, Description: *entry.Product.Description, Category: *entry.Product.Category, ImageURL: *entry.Product.ImageURL, RequiresPrescription: *entry.Product.RequiresPrescription})
			if err != nil {
				util.RespondWithInternalError(w)
				log.Printf("%v\n", err)
				return
			}
			updates++
		}

		// 3.4. Создание недостающих xref'ов
		for _, ref := range missing_xrefs {
			_, err := h.repo_xref.Create(&model.ProductXref{RefKey: *ref.RefKey, RefValue: *ref.RefValue, ProductID: id})
			if err != nil {
				util.RespondWithInternalError(w)
				log.Printf("%v\n", err)
				return
			}
			xrefs++
		}
	}

	// 4. Ответ
	util.RespondWithDocument(w, map[string]string{"inserts": fmt.Sprintf("%d", inserts), "updates": fmt.Sprintf("%d", updates), "xrefs": fmt.Sprintf("%d", xrefs)})
}

package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/StrelaDevelop/Backend/internal/model"
	"github.com/StrelaDevelop/Backend/internal/repository"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/go-chi/chi/v5"
)

type OrdersHandler interface {
	Routes() chi.Router
}

type ordersHandler struct {
	orders   repository.OrdersRepository
	users    repository.UsersRepository
	products repository.ProductsRepository
	jwt      service.JwtService
}

func NewOrdersHandler(orders repository.OrdersRepository, users repository.UsersRepository, products repository.ProductsRepository, jwt service.JwtService) OrdersHandler {
	return &ordersHandler{orders: orders, users: users, products: products, jwt: jwt}
}

func (h *ordersHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.With(h.jwt.AuthMiddleware()).Get("/", h.handleList)
	r.With(h.jwt.AuthMiddleware()).Post("/", h.handleCreate)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Patch("/{orderID}/status", h.handleUpdateStatus)

	return r
}

func (h *ordersHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ProductID *int64 `json:"product_id"`
		Items     []struct {
			ProductID *int64 `json:"product_id"`
			Quantity  *int   `json:"quantity"`
		} `json:"items"`
		PharmacyID      *int64  `json:"pharmacy_id"`
		PharmacyName    *string `json:"pharmacy_name"`
		PharmacyAddress *string `json:"pharmacy_address"`
	}

	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "invalid request body"})
		return
	}
	req.PharmacyName = util.TrimStringPointer(req.PharmacyName)
	req.PharmacyAddress = util.TrimStringPointer(req.PharmacyAddress)

	validation := map[string]string{}
	if req.PharmacyName == nil || *req.PharmacyName == "" {
		validation["pharmacy_name"] = "pharmacy_name is required"
	}
	if req.PharmacyAddress == nil || *req.PharmacyAddress == "" {
		validation["pharmacy_address"] = "pharmacy_address is required"
	}
	if len(validation) > 0 {
		util.RespondWithValidationError(w, validation)
		return
	}

	order := &model.Order{
		UserID:          userID,
		PharmacyID:      req.PharmacyID,
		PharmacyName:    *req.PharmacyName,
		PharmacyAddress: *req.PharmacyAddress,
		Status:          "reserved",
	}

	items, err := h.requestedOrderItems(req.ProductID, req.Items, userID)
	if err == sql.ErrNoRows {
		util.RespondWithValidationError(w, map[string]string{"cart": "cart is empty"})
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	for _, item := range items {
		if item.PrescriptionStatus == "rejected" {
			order.Status = "rejected"
			break
		}
	}

	var created *model.Order
	if len(items) == 0 {
		created, err = h.orders.CreateFromCart(order)
	} else {
		created, err = h.orders.Create(order, items)
	}
	if util.IsForeignKeyViolation(err) {
		util.RespondWithValidationError(w, map[string]string{"product_id": "product not found"})
		return
	} else if err == sql.ErrNoRows {
		util.RespondWithValidationError(w, map[string]string{"cart": "cart is empty"})
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, orderResponse(created))
}

func (h *ordersHandler) requestedOrderItems(productID *int64, requestItems []struct {
	ProductID *int64 `json:"product_id"`
	Quantity  *int   `json:"quantity"`
}, userID int64) ([]model.OrderItem, error) {
	if productID == nil && len(requestItems) == 0 {
		return nil, nil
	}

	rawItems := requestItems
	if productID != nil {
		quantity := 1
		rawItems = append(rawItems, struct {
			ProductID *int64 `json:"product_id"`
			Quantity  *int   `json:"quantity"`
		}{ProductID: productID, Quantity: &quantity})
	}

	items := []model.OrderItem{}
	var approvedIdentity *bool
	for i, itemReq := range rawItems {
		if itemReq.ProductID == nil || *itemReq.ProductID <= 0 {
			return nil, fmt.Errorf("items.%d.product_id is required", i)
		}
		quantity := 1
		if itemReq.Quantity != nil && *itemReq.Quantity > 0 {
			quantity = *itemReq.Quantity
		}

		product, err := h.products.GetByID(*itemReq.ProductID)
		if err != nil {
			return nil, err
		}
		if product == nil {
			return nil, sql.ErrNoRows
		}

		orderItem := model.OrderItem{
			ProductID:            product.ID,
			ProductName:          product.Name,
			RequiresPrescription: product.RequiresPrescription,
			Quantity:             quantity,
			UnitAmount:           6900,
			PrescriptionStatus:   "not_required",
			PrescriptionComment:  "Рецепт для этого препарата не требуется",
		}
		if product.RequiresPrescription {
			if approvedIdentity == nil {
				value, err := h.users.HasApprovedIdentity(userID)
				if err != nil {
					return nil, err
				}
				approvedIdentity = &value
			}
			orderItem.PrescriptionStatus = "pending"
			orderItem.PrescriptionComment = "Нужно проверить рецепт при выдаче"
			if !*approvedIdentity {
				orderItem.PrescriptionStatus = "rejected"
				orderItem.PrescriptionComment = "Для рецептурного заказа необходимо пройти идентификацию"
			}
		}
		items = append(items, orderItem)
	}
	return items, nil
}

func (h *ordersHandler) handleList(w http.ResponseWriter, r *http.Request) {
	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	orders, err := h.orders.GetByUser(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	response := make([]map[string]any, len(orders))
	for i := range orders {
		response[i] = orderResponse(&orders[i])
	}
	util.RespondWithDocument(w, response)
}

func (h *ordersHandler) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "orderID"), 10, 64)
	if err != nil || orderID <= 0 {
		util.RespondWithValidationError(w, map[string]string{"order_id": "invalid order id"})
		return
	}

	type request struct {
		Status *string `json:"status"`
	}
	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "invalid request body"})
		return
	}
	req.Status = util.TrimStringPointer(req.Status)
	if req.Status == nil || !allowedOrderStatus(*req.Status) {
		util.RespondWithValidationError(w, map[string]string{"status": "unsupported order status"})
		return
	}

	order, err := h.orders.UpdateStatus(orderID, *req.Status)
	if err == sql.ErrNoRows || order == nil {
		util.RespondWithNotFoundError(w, "order not found")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, orderResponse(order))
}

func allowedOrderStatus(status string) bool {
	switch strings.TrimSpace(status) {
	case "created", "reserved", "ready_for_pickup", "identity_check", "completed", "cancelled", "rejected":
		return true
	default:
		return false
	}
}

func orderResponse(order *model.Order) map[string]any {
	if order == nil {
		return map[string]any{}
	}
	items := make([]map[string]any, len(order.Items))
	for i, item := range order.Items {
		items[i] = map[string]any{
			"id":                    item.ID,
			"product_id":            item.ProductID,
			"product_name":          item.ProductName,
			"requires_prescription": item.RequiresPrescription,
			"quantity":              item.Quantity,
			"unit_amount":           item.UnitAmount,
			"line_amount":           item.LineAmount,
			"prescription_status":   item.PrescriptionStatus,
			"prescription_comment":  item.PrescriptionComment,
		}
	}

	response := map[string]any{
		"id":               order.ID,
		"user_id":          order.UserID,
		"pharmacy_id":      order.PharmacyID,
		"pharmacy_name":    order.PharmacyName,
		"pharmacy_address": order.PharmacyAddress,
		"status":           order.Status,
		"total_amount":     order.TotalAmount,
		"items":            items,
		"created_at":       order.CreatedAt.Format(time.RFC3339),
		"updated_at":       order.UpdatedAt.Format(time.RFC3339),
	}
	if len(order.Items) > 0 {
		first := order.Items[0]
		response["product_id"] = first.ProductID
		response["product_name"] = first.ProductName
		response["requires_prescription"] = first.RequiresPrescription
		response["prescription_status"] = first.PrescriptionStatus
		response["prescription_comment"] = first.PrescriptionComment
	}
	return response
}

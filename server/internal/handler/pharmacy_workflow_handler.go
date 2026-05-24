package handler

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/StrelaDevelop/Backend/internal/repository"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/go-chi/chi/v5"
)

type PharmacyWorkflowHandler interface {
	Routes() chi.Router
}

type pharmacyWorkflowHandler struct {
	users                 repository.UsersRepository
	orders                repository.OrdersRepository
	face                  service.FaceAuthService
	prescriptions         service.EPrescriptionRegistryService
	passportEncryptionKey string
}

func NewPharmacyWorkflowHandler(
	users repository.UsersRepository,
	orders repository.OrdersRepository,
	face service.FaceAuthService,
	prescriptions service.EPrescriptionRegistryService,
	passportEncryptionKey string,
) PharmacyWorkflowHandler {
	return &pharmacyWorkflowHandler{
		users:                 users,
		orders:                orders,
		face:                  face,
		prescriptions:         prescriptions,
		passportEncryptionKey: passportEncryptionKey,
	}
}

func (h *pharmacyWorkflowHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Post("/identify", h.handleIdentifyByFace)
	r.Get("/profiles/{userID}/prescriptions", h.handleGetPrescriptions)
	r.Post("/orders/{orderID}/dispense", h.handleDispenseOrder)

	return r
}

func (h *pharmacyWorkflowHandler) handleIdentifyByFace(w http.ResponseWriter, r *http.Request) {
	photo, header, err := readMultipartImage(r, "face_photo")
	if err != nil {
		util.RespondWithValidationError(w, map[string]string{"face_photo": err.Error()})
		return
	}

	personID, err := h.face.Identify(r.Context(), photo, header.Filename, header.Header.Get("Content-Type"))
	if err != nil {
		if service.IsFaceValidationError(err) {
			util.RespondWithValidationError(w, map[string]string{"face_photo": faceIdentifyMessage(err)})
			return
		}
		util.RespondWithInternalError(w)
		log.Printf("pharmacy face identify failed: %v\n", err)
		return
	}
	if personID == "" {
		util.RespondWithNotFoundError(w, "client face was not recognized")
		return
	}

	userID, err := strconv.ParseInt(personID, 10, 64)
	if err != nil || userID <= 0 {
		util.RespondWithInternalError(w)
		log.Printf("face service returned invalid person_id=%s\n", personID)
		return
	}

	profile, orders, err := h.loadProfileWithOrders(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	if profile == nil {
		util.RespondWithNotFoundError(w, "client profile was not found")
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"profile": profile,
		"orders":  orders,
	})
}

func (h *pharmacyWorkflowHandler) handleGetPrescriptions(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil || userID <= 0 {
		util.RespondWithValidationError(w, map[string]string{"user_id": "invalid user id"})
		return
	}

	identity, err := h.users.GetLatestIdentityVerification(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	if identity == nil || identity.Status != "approved" {
		util.RespondWithValidationError(w, map[string]string{"identity": "approved identity was not found"})
		return
	}

	passport, err := openPassportEnvelope(identity.EncryptedPayload, h.passportEncryptionKey)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("passport decrypt failed user_id=%d: %v\n", userID, err)
		return
	}

	orders, err := h.orders.GetActiveByUser(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	productIDs := []int64{}
	for _, order := range orders {
		for _, item := range order.Items {
			if item.RequiresPrescription {
				productIDs = append(productIDs, item.ProductID)
			}
		}
	}

	prescriptions, err := h.prescriptions.GetPrescriptions(r.Context(), passport.PassportSeries, passport.PassportNumber, productIDs)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	response := make([]map[string]any, len(prescriptions))
	for i, prescription := range prescriptions {
		response[i] = map[string]any{
			"id":         prescription.ID,
			"product_id": prescription.ProductID,
			"gtin":       prescription.GTIN,
			"status":     prescription.Status,
		}
	}
	util.RespondWithDocument(w, map[string]any{"prescriptions": response})
}

func faceIdentifyMessage(err error) string {
	switch err.Error() {
	case "No face found in image":
		return "В кадре не найдено лицо"
	default:
		return err.Error()
	}
}

func (h *pharmacyWorkflowHandler) handleDispenseOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "orderID"), 10, 64)
	if err != nil || orderID <= 0 {
		util.RespondWithValidationError(w, map[string]string{"order_id": "invalid order id"})
		return
	}

	type request struct {
		ElectronicPrescriptions []service.EPrescriptionDispenseItem `json:"electronic_prescriptions"`
		PaperProductIDs         []int64                             `json:"paper_product_ids"`
	}
	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "invalid request body"})
		return
	}

	if err := h.prescriptions.MarkDispensed(r.Context(), orderID, req.ElectronicPrescriptions); err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	order, err := h.orders.Complete(orderID)
	if err == sql.ErrNoRows || order == nil {
		util.RespondWithNotFoundError(w, "order not found")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	profile, orders, err := h.loadProfileWithOrders(order.UserID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	util.RespondWithDocument(w, map[string]any{
		"profile": profile,
		"orders":  orders,
	})
}

func (h *pharmacyWorkflowHandler) loadProfileWithOrders(userID int64) (map[string]any, []map[string]any, error) {
	user, err := h.users.GetById(userID)
	if err != nil || user == nil {
		return nil, nil, err
	}

	orders, err := h.orders.GetActiveByUser(userID)
	if err != nil {
		return nil, nil, err
	}

	responseOrders := make([]map[string]any, len(orders))
	for i := range orders {
		responseOrders[i] = orderResponse(&orders[i])
	}

	profile := map[string]any{
		"id":               user.ID,
		"name":             user.Name,
		"phone":            user.Phone,
		"email":            user.Email,
		"balance":          user.Balance,
		"face_enrolled":    user.FaceEnrolledAt != nil,
		"face_enrolled_at": user.FaceEnrolledAt,
		"created_at":       user.CreatedAt.Format(time.RFC3339),
	}
	return profile, responseOrders, nil
}

type passportEnvelopePayload struct {
	PassportSeries string `json:"passport_series"`
	PassportNumber string `json:"passport_number"`
}

func openPassportEnvelope(envelope string, secret string) (*passportEnvelopePayload, error) {
	const prefix = "encrypted:v1:"
	if len(envelope) <= len(prefix) || envelope[:len(prefix)] != prefix {
		return nil, fmt.Errorf("unsupported passport envelope")
	}

	raw, err := base64.StdEncoding.DecodeString(envelope[len(prefix):])
	if err != nil {
		return nil, err
	}

	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(raw) <= gcm.NonceSize() {
		return nil, fmt.Errorf("passport envelope is too short")
	}

	nonce := raw[:gcm.NonceSize()]
	ciphertext := raw[gcm.NonceSize():]
	payload, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	fields := passportEnvelopePayload{}
	if err := json.Unmarshal(payload, &fields); err != nil {
		return nil, err
	}
	return &fields, nil
}

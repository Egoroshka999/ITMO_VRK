package handler

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/StrelaDevelop/Backend/internal/model"
	"github.com/StrelaDevelop/Backend/internal/repository"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

type UsersHandler interface {
	Routes() chi.Router
}

type usersHandler struct {
	repo                  repository.UsersRepository
	jwt                   service.JwtService
	face                  service.FaceAuthService
	passportEncryptionKey string
}

func NewUsersHandler(repo repository.UsersRepository, jwt service.JwtService, face service.FaceAuthService, passportEncryptionKey string) UsersHandler {
	return &usersHandler{repo: repo, jwt: jwt, face: face, passportEncryptionKey: passportEncryptionKey}
}

func (h *usersHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Post("/register", h.handleRegister)
	r.Post("/login", h.handleLogin)
	r.With(h.jwt.AuthMiddleware()).Get("/identity", h.handleIdentityStatus)
	r.With(h.jwt.AuthMiddleware()).Post("/identity/submit", h.handleIdentitySubmit)
	r.With(h.jwt.AuthMiddleware()).Get("/profile", h.handleProfile)
	r.With(h.jwt.AuthMiddleware()).Put("/profile", h.handleUpdateProfile)
	r.With(h.jwt.AuthMiddleware()).Post("/change-password", h.handleChangePassword)
	r.With(h.jwt.AuthMiddleware()).Get("/purchase-history", h.handlePurchaseHistory)
	r.With(h.jwt.AuthMiddleware()).Post("/generate-qr", h.handleGenerateQR)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Post("/balance", h.handleChangeBalance)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Patch("/identity/{verificationID}/status", h.handleIdentityStatusUpdate)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Get("/{userID}/balance-history", h.handleGetBalanceHistory)

	return r
}

func (h *usersHandler) handleIdentitySubmit(w http.ResponseWriter, r *http.Request) {
	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	if err := r.ParseMultipartForm(12 << 20); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "unable to read multipart data"})
		return
	}

	validation := map[string]string{}

	passportPhoto, passportHeader, err := readMultipartImage(r, "passport_photo")
	if err != nil {
		validation["passport_photo"] = err.Error()
	}
	facePhoto, faceHeader, err := readMultipartImage(r, "face_photo")
	if err != nil {
		validation["face_photo"] = err.Error()
	}
	if len(validation) > 0 {
		util.RespondWithValidationError(w, validation)
		return
	}

	fields, err := h.face.RecognizePassport(r.Context(), passportPhoto, passportHeader.Filename, passportHeader.Header.Get("Content-Type"))
	if err != nil {
		log.Printf("passport ocr failed user_id=%d: %v\n", userID, err)
		util.RespondWithValidationError(w, map[string]string{"passport_photo": "Не удалось распознать данные паспорта"})
		return
	}

	match, err := h.face.VerifyPassportFace(
		r.Context(),
		passportPhoto,
		passportHeader.Filename,
		passportHeader.Header.Get("Content-Type"),
		facePhoto,
		faceHeader.Filename,
		faceHeader.Header.Get("Content-Type"),
	)
	if err != nil {
		log.Printf("passport face verify failed user_id=%d: %v\n", userID, err)
		util.RespondWithValidationError(w, map[string]string{"face_photo": passportFaceVerifyMessage(err)})
		return
	}
	if match.Decision == "review" {
		log.Printf("passport face requires review user_id=%d score=%.4f threshold=%.4f\n", userID, match.Score, match.Threshold)
		util.RespondWithValidationError(w, map[string]string{"face_photo": "Лицо похоже на фотографию в паспорте, но качество снимка требует повторной съемки или ручной проверки"})
		return
	}
	if match.Decision != "match" {
		log.Printf("passport face mismatch user_id=%d score=%.4f threshold=%.4f\n", userID, match.Score, match.Threshold)
		util.RespondWithValidationError(w, map[string]string{"face_photo": "Лицо на фото не совпадает с фотографией в паспорте"})
		return
	}

	payload, err := json.Marshal(fields)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	encryptedPayload, err := secureEnvelope(payload, h.passportEncryptionKey)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("identity payload encryption failed user_id=%d: %v\n", userID, err)
		return
	}

	status, comment, err := h.registerIdentityFace(r, userID, facePhoto, faceHeader.Filename, faceHeader.Header.Get("Content-Type"))
	if err != nil {
		util.RespondWithValidationError(w, map[string]string{"face_photo": comment})
		return
	}
	verification, err := h.repo.CreateIdentityVerification(&model.IdentityVerification{
		UserID:             userID,
		DocumentSeriesHash: stableHash(fields.PassportSeries),
		DocumentNumberHash: stableHash(fields.PassportNumber),
		EncryptedPayload:   encryptedPayload,
		PassportPhotoRef:   fmt.Sprintf("identity://%d/passport/%s/%d", userID, passportHeader.Filename, len(passportPhoto)),
		FacePhotoRef:       fmt.Sprintf("identity://%d/face/%s/%d", userID, faceHeader.Filename, len(facePhoto)),
		Status:             status,
		ReviewComment:      comment,
	})
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, identityResponse(verification))
}

func (h *usersHandler) registerIdentityFace(r *http.Request, userID int64, facePhoto []byte, faceFilename string, faceContentType string) (string, string, error) {
	personID := strconv.FormatInt(userID, 10)
	if err := h.face.Enroll(r.Context(), personID, facePhoto, faceFilename, faceContentType); err != nil {
		log.Printf("identity face enroll failed user_id=%d: %v\n", userID, err)
		return "rejected", faceEnrollMessage(err), err
	}
	if err := h.repo.SetFaceEnrolled(userID, sql.NullTime{Time: time.Now().UTC(), Valid: true}); err != nil {
		log.Printf("identity face enrolled flag failed user_id=%d: %v\n", userID, err)
		return "rejected", "Не удалось сохранить биометрический шаблон", err
	}
	return "approved", "Идентификация успешно завершена", nil
}

func passportFaceVerifyMessage(err error) string {
	if service.IsFaceValidationError(err) {
		switch err.Error() {
		case "No face found in image":
			return "Не удалось найти лицо на фото паспорта или селфи"
		case "File must be an image":
			return "Файл должен быть изображением"
		case "Image is empty":
			return "Изображение пустое"
		default:
			return "Не удалось сравнить лицо с фотографией в паспорте"
		}
	}
	return "Не удалось проверить совпадение лица с паспортом"
}

func faceEnrollMessage(err error) string {
	if service.IsFaceValidationError(err) {
		switch err.Error() {
		case "No face found in image":
			return "Не удалось найти лицо на фотографии"
		case "File must be an image":
			return "Файл должен быть изображением"
		case "Image is empty":
			return "Изображение пустое"
		default:
			return "Не удалось зарегистрировать биометрический шаблон"
		}
	}
	return "Не удалось зарегистрировать биометрический шаблон"
}

func (h *usersHandler) handleIdentityStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	verification, err := h.repo.GetLatestIdentityVerification(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	if verification == nil {
		util.RespondWithDocument(w, map[string]any{
			"status":      "not_submitted",
			"is_verified": false,
		})
		return
	}

	util.RespondWithDocument(w, identityResponse(verification))
}

func stableHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return fmt.Sprintf("%x", sum[:])
}

func secureEnvelope(payload []byte, secret string) (string, error) {
	if secret == "" {
		return "", fmt.Errorf("passport encryption key is empty")
	}

	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", fmt.Errorf("failed to create passport cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create passport gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate passport nonce: %w", err)
	}

	ciphertext := gcm.Seal(nil, nonce, payload, nil)
	envelope := append(nonce, ciphertext...)
	return "encrypted:v1:" + base64.StdEncoding.EncodeToString(envelope), nil
}

func identityResponse(v *model.IdentityVerification) map[string]any {
	return map[string]any{
		"id":             v.ID,
		"status":         v.Status,
		"is_verified":    v.Status == "approved",
		"review_comment": v.ReviewComment,
		"created_at":     v.CreatedAt.Format(time.RFC3339),
		"updated_at":     v.UpdatedAt.Format(time.RFC3339),
	}
}

func (h *usersHandler) handleIdentityStatusUpdate(w http.ResponseWriter, r *http.Request) {
	verificationID, err := strconv.ParseInt(chi.URLParam(r, "verificationID"), 10, 64)
	if err != nil || verificationID <= 0 {
		util.RespondWithValidationError(w, map[string]string{"verification_id": "Некорректный ID заявки"})
		return
	}

	type request struct {
		Status        *string `json:"status"`
		ReviewComment *string `json:"review_comment"`
	}
	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Status = util.TrimStringPointer(req.Status)
	req.ReviewComment = util.TrimStringPointer(req.ReviewComment)
	if req.Status == nil || (*req.Status != "approved" && *req.Status != "rejected" && *req.Status != "pending") {
		util.RespondWithValidationError(w, map[string]string{"status": "Допустимые значения: approved, rejected, pending"})
		return
	}
	comment := ""
	if req.ReviewComment != nil {
		comment = *req.ReviewComment
	}

	verification, err := h.repo.UpdateIdentityVerificationStatus(verificationID, *req.Status, comment)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	if verification == nil {
		util.RespondWithNotFoundError(w, "Заявка на идентификацию не найдена")
		return
	}

	util.RespondWithDocument(w, identityResponse(verification))
}

func (h *usersHandler) handleRegister(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Name     *string `json:"name"`
		Phone    *string `json:"phone"`
		Email    *string `json:"email"`
		Password *string `json:"password"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Name, req.Phone, req.Email, req.Password = util.TrimStringPointer(req.Name), util.TrimStringPointer(req.Phone), util.TrimStringPointer(req.Email), util.TrimStringPointer(req.Password)
	errors := util.ValidateUserRegisterFields(req.Name, req.Phone, req.Email, req.Password)
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	user, err := h.repo.Create(&model.User{Name: *req.Name, Phone: *req.Phone, Email: *req.Email, PasswordHash: string(hash)})
	if util.IsUniqueViolation(err) {
		util.RespondWithValidationError(w, map[string]string{"phone": "Пользователь с таким телефоном или email уже существует", "email": "Пользователь с таким телефоном или email уже существует"})
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]int64{"id": user.ID})
}

func (h *usersHandler) handleLogin(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Login    *string `json:"login"`
		Password *string `json:"password"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Login, req.Password = util.TrimStringPointer(req.Login), util.TrimStringPointer(req.Password)
	errors := util.ValidateUserLoginFields(req.Login, req.Password)
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	user, err := h.repo.GetByLogin(*req.Login)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	} else if user == nil {
		util.RespondWithUnauthorizedError(w, "Неверный логин или пароль")
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(*req.Password))
	if err != nil {
		util.RespondWithUnauthorizedError(w, "Неверный логин или пароль")
		return
	}

	token, err := h.jwt.GenerateAuthToken(user.ID, user.IsAdmin)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]any{"token": token})
}

func (h *usersHandler) handleProfile(w http.ResponseWriter, r *http.Request) {
	user_id, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	user, err := h.repo.GetById(user_id)
	if err != nil || user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"id":               user.ID,
		"is_admin":         user.IsAdmin,
		"name":             user.Name,
		"phone":            user.Phone,
		"email":            user.Email,
		"balance":          user.Balance,
		"face_enrolled":    user.FaceEnrolledAt != nil,
		"face_enrolled_at": user.FaceEnrolledAt,
		"created_at":       user.CreatedAt,
	})
}

func (h *usersHandler) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Name  *string `json:"name"`
		Phone *string `json:"phone"`
		Email *string `json:"email"`
	}

	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Name = util.TrimStringPointer(req.Name)
	req.Phone = util.TrimStringPointer(req.Phone)
	req.Email = util.TrimStringPointer(req.Email)

	errorsMap := util.ValidateUserProfileUpdateFields(req.Name, req.Phone, req.Email)
	if len(errorsMap) > 0 {
		util.RespondWithValidationError(w, errorsMap)
		return
	}

	user, err := h.repo.UpdateProfile(userID, *req.Name, *req.Phone, *req.Email)
	if util.IsUniqueViolation(err) {
		util.RespondWithValidationError(w, map[string]string{
			"phone": "Пользователь с таким телефоном или email уже существует",
			"email": "Пользователь с таким телефоном или email уже существует",
		})
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	} else if user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"id":               user.ID,
		"is_admin":         user.IsAdmin,
		"name":             user.Name,
		"phone":            user.Phone,
		"email":            user.Email,
		"balance":          user.Balance,
		"face_enrolled":    user.FaceEnrolledAt != nil,
		"face_enrolled_at": user.FaceEnrolledAt,
		"created_at":       user.CreatedAt,
	})
}

func (h *usersHandler) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	type request struct {
		CurrentPassword *string `json:"current_password"`
		NewPassword     *string `json:"new_password"`
	}

	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.CurrentPassword = util.TrimStringPointer(req.CurrentPassword)
	req.NewPassword = util.TrimStringPointer(req.NewPassword)

	errorsMap := util.ValidateUserPasswordChangeFields(req.CurrentPassword, req.NewPassword)
	if len(errorsMap) > 0 {
		util.RespondWithValidationError(w, errorsMap)
		return
	}

	user, err := h.repo.GetById(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	} else if user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(*req.CurrentPassword)); err != nil {
		util.RespondWithUnauthorizedError(w, "Текущий пароль указан неверно")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(*req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	if err := h.repo.UpdatePasswordHash(userID, string(hash)); err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]string{"message": "Пароль обновлен"})
}

func (h *usersHandler) handlePurchaseHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	history, err := h.repo.GetPurchaseHistory(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	type responseEntry struct {
		ID              int64  `json:"id"`
		UserID          int64  `json:"user_id"`
		PharmacyID      *int64 `json:"pharmacy_id"`
		PharmacyName    string `json:"pharmacy_name"`
		PharmacyAddress string `json:"pharmacy_address"`
		Summary         string `json:"summary"`
		Status          string `json:"status"`
		ItemCount       int    `json:"item_count"`
		TotalAmount     int64  `json:"total_amount"`
		PurchasedAt     string `json:"purchased_at"`
		CreatedAt       string `json:"created_at"`
	}

	response := make([]responseEntry, len(history))
	for i, item := range history {
		response[i] = responseEntry{
			ID:              item.ID,
			UserID:          item.UserID,
			PharmacyID:      item.PharmacyID,
			PharmacyName:    item.PharmacyName,
			PharmacyAddress: item.PharmacyAddress,
			Summary:         item.Summary,
			Status:          item.Status,
			ItemCount:       item.ItemCount,
			TotalAmount:     item.TotalAmount,
			PurchasedAt:     item.PurchasedAt.Format(time.RFC3339),
			CreatedAt:       item.CreatedAt.Format(time.RFC3339),
		}
	}

	util.RespondWithDocument(w, response)
}

func (h *usersHandler) handleGenerateQR(w http.ResponseWriter, r *http.Request) {
	user_id, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	user, err := h.repo.GetById(user_id)
	if err != nil || user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	token, err := h.jwt.GenerateLoyaltyToken(user.ID, user.Balance)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]any{"token": token})
}

func (h *usersHandler) handleChangeBalance(w http.ResponseWriter, r *http.Request) {
	type request struct {
		UserID *int64  `json:"user_id"`
		Delta  *int64  `json:"delta"`
		Reason *string `json:"reason"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Reason = util.TrimStringPointer(req.Reason)
	errorsMap := util.ValidateUserBalanceChangeFields(req.UserID, req.Delta, req.Reason)
	if len(errorsMap) > 0 {
		util.RespondWithValidationError(w, errorsMap)
		return
	}

	adminID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	change, err := h.repo.ChangeBalance(*req.UserID, adminID, *req.Delta, *req.Reason)
	if err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	} else if errors.Is(err, repository.ErrNegativeBalance) {
		util.RespondWithValidationError(w, map[string]string{"delta": "Недостаточно баллов для списания"})
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"id":             change.ID,
		"user_id":        change.UserID,
		"changed_by":     change.ChangedByUserID,
		"delta":          change.Delta,
		"balance_before": change.BalanceBefore,
		"balance_after":  change.BalanceAfter,
		"reason":         change.Reason,
		"created_at":     change.CreatedAt,
	})
}

func (h *usersHandler) handleGetBalanceHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil || userID <= 0 {
		util.RespondWithValidationError(w, map[string]string{"user_id": "Некорректный ID пользователя"})
		return
	}

	user, err := h.repo.GetById(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	} else if user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	changes, err := h.repo.GetBalanceHistory(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	type responseEntry struct {
		ID                int64   `json:"id"`
		UserID            int64   `json:"user_id"`
		ChangedByUserID   *int64  `json:"changed_by_user_id"`
		ChangedByUserName *string `json:"changed_by_user_name"`
		Delta             int64   `json:"delta"`
		BalanceBefore     int64   `json:"balance_before"`
		BalanceAfter      int64   `json:"balance_after"`
		Reason            string  `json:"reason"`
		CreatedAt         string  `json:"created_at"`
	}

	response := make([]responseEntry, len(changes))
	for i, change := range changes {
		response[i] = responseEntry{
			ID:                change.ID,
			UserID:            change.UserID,
			ChangedByUserID:   change.ChangedByUserID,
			ChangedByUserName: change.ChangedByUserName,
			Delta:             change.Delta,
			BalanceBefore:     change.BalanceBefore,
			BalanceAfter:      change.BalanceAfter,
			Reason:            change.Reason,
			CreatedAt:         change.CreatedAt.Format(time.RFC3339),
		}
	}

	util.RespondWithDocument(w, response)
}

func readMultipartImage(r *http.Request, fieldName string) ([]byte, *multipart.FileHeader, error) {
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		return nil, nil, fmt.Errorf("не удалось прочитать multipart-данные")
	}

	file, header, err := r.FormFile(fieldName)
	if err != nil {
		return nil, nil, fmt.Errorf("файл %s обязателен", fieldName)
	}
	defer file.Close()

	if header.Size == 0 {
		return nil, nil, fmt.Errorf("пустое изображение")
	}

	payload, err := io.ReadAll(file)
	if err != nil {
		return nil, nil, fmt.Errorf("не удалось прочитать изображение")
	}

	return payload, header, nil
}

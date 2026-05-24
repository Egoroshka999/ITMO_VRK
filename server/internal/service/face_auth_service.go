package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"
	"strings"
	"time"
)

type FaceAuthService interface {
	Enroll(ctx context.Context, personID string, image []byte, filename string, contentType string) error
	Identify(ctx context.Context, image []byte, filename string, contentType string) (string, error)
	RecognizePassport(ctx context.Context, image []byte, filename string, contentType string) (*PassportFields, error)
	VerifyPassportFace(ctx context.Context, passportImage []byte, passportFilename string, passportContentType string, faceImage []byte, faceFilename string, faceContentType string) (*PassportFaceMatch, error)
}

type faceAuthService struct {
	baseURL string
	client  *http.Client
}

type faceIdentifyResponse struct {
	Decision  string `json:"decision"`
	BestMatch *struct {
		PersonID string `json:"person_id"`
	} `json:"best_match"`
}

type PassportFields struct {
	PassportSeries string  `json:"passport_series"`
	PassportNumber string  `json:"passport_number"`
	IssuedBy       string  `json:"issued_by"`
	IssueDate      string  `json:"issue_date"`
	DepartmentCode string  `json:"department_code"`
	LastName       string  `json:"last_name"`
	FirstName      string  `json:"first_name"`
	Patronymic     string  `json:"patronymic"`
	FullName       string  `json:"full_name"`
	Gender         string  `json:"gender"`
	BirthDate      string  `json:"birth_date"`
	BirthYear      string  `json:"birth_year"`
	BirthPlace     string  `json:"birth_place"`
	RawText        string  `json:"raw_text"`
	Confidence     float64 `json:"confidence"`
}

type PassportFaceMatch struct {
	Decision  string  `json:"decision"`
	Threshold float64 `json:"threshold"`
	Score     float64 `json:"score"`
}

type faceErrorResponse struct {
	Detail  string `json:"detail"`
	Message string `json:"message"`
}

type FaceServiceError struct {
	StatusCode int
	Message    string
}

func (e *FaceServiceError) Error() string {
	return e.Message
}

func IsFaceValidationError(err error) bool {
	var faceErr *FaceServiceError
	return errors.As(err, &faceErr) && faceErr.StatusCode >= 400 && faceErr.StatusCode < 500
}

func NewFaceAuthService(baseURL string) FaceAuthService {
	return &faceAuthService{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 90 * time.Second},
	}
}

func (s *faceAuthService) Enroll(ctx context.Context, personID string, image []byte, filename string, contentType string) error {
	log.Printf("face enroll start base_url=%s person_id=%s filename=%s", s.baseURL, personID, filename)
	resp, err := s.sendMultipartRequest(
		ctx,
		http.MethodPost,
		"/v1/enroll",
		"image",
		filename,
		contentType,
		image,
		map[string]string{"person_id": personID},
	)
	if err != nil {
		log.Printf("face enroll primary request error path=/v1/enroll err=%v", err)
		return err
	}
	defer resp.Body.Close()
	log.Printf("face enroll primary response path=/v1/enroll status=%d", resp.StatusCode)

	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		log.Printf("face enroll fallback path=/register")
		resp, err = s.sendMultipartRequest(
			ctx,
			http.MethodPost,
			"/register",
			"photo",
			filename,
			contentType,
			image,
			map[string]string{"user_id": personID},
		)
		if err != nil {
			log.Printf("face enroll fallback request error path=/register err=%v", err)
			return err
		}
		defer resp.Body.Close()
		log.Printf("face enroll fallback response path=/register status=%d", resp.StatusCode)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("face enroll success person_id=%s status=%d", personID, resp.StatusCode)
		return nil
	}

	log.Printf("face enroll failed person_id=%s status=%d", personID, resp.StatusCode)
	return newFaceServiceError(resp)
}

func (s *faceAuthService) Identify(ctx context.Context, image []byte, filename string, contentType string) (string, error) {
	log.Printf("face identify start base_url=%s filename=%s", s.baseURL, filename)
	resp, err := s.sendMultipartRequest(
		ctx,
		http.MethodPost,
		"/v1/identify",
		"image",
		filename,
		contentType,
		image,
		nil,
	)
	if err != nil {
		log.Printf("face identify primary request error path=/v1/identify err=%v", err)
		return "", err
	}
	defer resp.Body.Close()
	log.Printf("face identify primary response path=/v1/identify status=%d", resp.StatusCode)

	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		log.Printf("face identify fallback path=/identify")
		resp, err = s.sendMultipartRequest(
			ctx,
			http.MethodPost,
			"/identify",
			"photo",
			filename,
			contentType,
			image,
			nil,
		)
		if err != nil {
			log.Printf("face identify fallback request error path=/identify err=%v", err)
			return "", err
		}
		defer resp.Body.Close()
		log.Printf("face identify fallback response path=/identify status=%d", resp.StatusCode)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("face identify failed status=%d", resp.StatusCode)
		return "", newFaceServiceError(resp)
	}

	var payload faceIdentifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		log.Printf("face identify decode error err=%v", err)
		return "", fmt.Errorf("failed to decode face identify response: %w", err)
	}
	if payload.Decision != "match" || payload.BestMatch == nil || payload.BestMatch.PersonID == "" {
		log.Printf("face identify no match decision=%s", payload.Decision)
		return "", nil
	}
	log.Printf("face identify success person_id=%s", payload.BestMatch.PersonID)
	return payload.BestMatch.PersonID, nil
}

func (s *faceAuthService) RecognizePassport(ctx context.Context, image []byte, filename string, contentType string) (*PassportFields, error) {
	log.Printf("passport ocr start base_url=%s filename=%s", s.baseURL, filename)
	resp, err := s.sendMultipartRequest(
		ctx,
		http.MethodPost,
		"/v1/passport/recognize",
		"image",
		filename,
		contentType,
		image,
		nil,
	)
	if err != nil {
		log.Printf("passport ocr request error path=/v1/passport/recognize err=%v", err)
		return nil, err
	}
	defer resp.Body.Close()
	log.Printf("passport ocr response path=/v1/passport/recognize status=%d", resp.StatusCode)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("passport ocr failed status=%d", resp.StatusCode)
		return nil, newFaceServiceError(resp)
	}

	var payload PassportFields
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		log.Printf("passport ocr decode error err=%v", err)
		return nil, fmt.Errorf("failed to decode passport ocr response: %w", err)
	}
	if payload.PassportSeries == "" || payload.PassportNumber == "" {
		return nil, fmt.Errorf("passport series or number was not recognized")
	}
	return &payload, nil
}

func (s *faceAuthService) VerifyPassportFace(ctx context.Context, passportImage []byte, passportFilename string, passportContentType string, faceImage []byte, faceFilename string, faceContentType string) (*PassportFaceMatch, error) {
	log.Printf("passport face verify start base_url=%s passport_filename=%s face_filename=%s", s.baseURL, passportFilename, faceFilename)
	resp, err := s.sendMultipartFilesRequest(
		ctx,
		http.MethodPost,
		"/v1/passport/verify-face",
		[]multipartFile{
			{fieldName: "passport_image", filename: passportFilename, contentType: passportContentType, payload: passportImage},
			{fieldName: "face_image", filename: faceFilename, contentType: faceContentType, payload: faceImage},
		},
		nil,
	)
	if err != nil {
		log.Printf("passport face verify request error path=/v1/passport/verify-face err=%v", err)
		return nil, err
	}
	defer resp.Body.Close()
	log.Printf("passport face verify response path=/v1/passport/verify-face status=%d", resp.StatusCode)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("passport face verify failed status=%d", resp.StatusCode)
		return nil, newFaceServiceError(resp)
	}

	var payload PassportFaceMatch
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		log.Printf("passport face verify decode error err=%v", err)
		return nil, fmt.Errorf("failed to decode passport face verify response: %w", err)
	}
	return &payload, nil
}

type multipartFile struct {
	fieldName   string
	filename    string
	contentType string
	payload     []byte
}

func (s *faceAuthService) sendMultipartRequest(
	ctx context.Context,
	method string,
	path string,
	fileField string,
	filename string,
	contentType string,
	image []byte,
	fields map[string]string,
) (*http.Response, error) {
	return s.sendMultipartFilesRequest(
		ctx,
		method,
		path,
		[]multipartFile{{fieldName: fileField, filename: filename, contentType: contentType, payload: image}},
		fields,
	)
}

func (s *faceAuthService) sendMultipartFilesRequest(
	ctx context.Context,
	method string,
	path string,
	files []multipartFile,
	fields map[string]string,
) (*http.Response, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, fmt.Errorf("failed to write multipart field %s: %w", key, err)
		}
	}

	for _, file := range files {
		part, err := createFormFileWithContentType(writer, file.fieldName, file.filename, file.contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to create multipart file %s: %w", file.fieldName, err)
		}
		if _, err := part.Write(file.payload); err != nil {
			return nil, fmt.Errorf("failed to write multipart file %s: %w", file.fieldName, err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to finalize multipart payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, s.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("face service request failed: %w", err)
	}
	return resp, nil
}

func createFormFileWithContentType(writer *multipart.Writer, fieldName string, filename string, contentType string) (io.Writer, error) {
	if contentType == "" {
		contentType = mime.TypeByExtension(strings.ToLower(filepath.Ext(filename)))
	}
	if contentType == "" {
		contentType = "image/jpeg"
	}

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, fieldName, filename))
	header.Set("Content-Type", contentType)
	return writer.CreatePart(header)
}

func parseFaceServiceError(resp *http.Response) string {
	payload, err := io.ReadAll(resp.Body)
	if err != nil || len(payload) == 0 {
		return resp.Status
	}

	var apiError faceErrorResponse
	if err := json.Unmarshal(payload, &apiError); err == nil {
		if apiError.Message != "" {
			return apiError.Message
		}
		if apiError.Detail != "" {
			return apiError.Detail
		}
	}

	return string(payload)
}

func newFaceServiceError(resp *http.Response) error {
	message := parseFaceServiceError(resp)
	if message == "" {
		message = resp.Status
	}
	return &FaceServiceError{StatusCode: resp.StatusCode, Message: message}
}

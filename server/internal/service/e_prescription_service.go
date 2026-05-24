package service

import (
	"context"
	"fmt"
	"strconv"
)

type EPrescription struct {
	ID             string
	PassportSeries string
	PassportNumber string
	ProductID      int64
	GTIN           string
	Status         string
}

type EPrescriptionRegistryService interface {
	GetPrescriptions(ctx context.Context, passportSeries string, passportNumber string, productIDs []int64) ([]EPrescription, error)
	MarkDispensed(ctx context.Context, orderID int64, prescriptions []EPrescriptionDispenseItem) error
}

type EPrescriptionDispenseItem struct {
	PrescriptionID string `json:"prescription_id"`
	ProductID      int64  `json:"product_id"`
	GTIN           string `json:"gtin"`
}

type mockEPrescriptionRegistryService struct{}

func NewMockEPrescriptionRegistryService() EPrescriptionRegistryService {
	return &mockEPrescriptionRegistryService{}
}

func (s *mockEPrescriptionRegistryService) GetPrescriptions(ctx context.Context, passportSeries string, passportNumber string, productIDs []int64) ([]EPrescription, error) {
	_ = ctx

	prescriptions := make([]EPrescription, 0, len(productIDs))
	for _, productID := range productIDs {
		if productID <= 0 || productID%2 != 0 {
			continue
		}
		prescriptions = append(prescriptions, EPrescription{
			ID:             fmt.Sprintf("ER-%s-%s-%d", passportSeries, passportNumber, productID),
			PassportSeries: passportSeries,
			PassportNumber: passportNumber,
			ProductID:      productID,
			GTIN:           gtinForProduct(productID),
			Status:         "active",
		})
	}
	return prescriptions, nil
}

func (s *mockEPrescriptionRegistryService) MarkDispensed(ctx context.Context, orderID int64, prescriptions []EPrescriptionDispenseItem) error {
	_ = ctx
	_ = orderID
	_ = prescriptions
	return nil
}

func gtinForProduct(productID int64) string {
	return "0460" + fmt.Sprintf("%010s", strconv.FormatInt(productID, 10))
}

package model

import "time"

type User struct {
	ID      int64
	IsAdmin bool

	Name         string
	Phone        string
	Email        string
	PasswordHash string

	Balance        int64
	FaceEnrolledAt *time.Time

	CreatedAt time.Time
}

type LoyaltyPointsChange struct {
	ID int64

	UserID int64

	ChangedByUserID   *int64
	ChangedByUserName *string

	Delta         int64
	BalanceBefore int64
	BalanceAfter  int64
	Reason        string

	CreatedAt time.Time
}

type PurchaseHistoryEntry struct {
	ID int64

	UserID int64

	PharmacyID      *int64
	PharmacyName    string
	PharmacyAddress string
	Summary         string
	Status          string
	ItemCount       int
	TotalAmount     int64

	PurchasedAt time.Time
	CreatedAt   time.Time
}

type IdentityVerification struct {
	ID int64

	UserID int64

	DocumentSeriesHash string
	DocumentNumberHash string
	EncryptedPayload   string
	PassportPhotoRef   string
	FacePhotoRef       string
	Status             string
	ReviewComment      string

	CreatedAt time.Time
	UpdatedAt time.Time
}

type Order struct {
	ID int64

	UserID int64

	PharmacyID      *int64
	PharmacyName    string
	PharmacyAddress string
	Status          string
	TotalAmount     int64
	Items           []OrderItem

	CreatedAt time.Time
	UpdatedAt time.Time
}

type OrderItem struct {
	ID int64

	OrderID   int64
	ProductID int64

	ProductName          string
	RequiresPrescription bool
	Quantity             int
	UnitAmount           int64
	LineAmount           int64
	PrescriptionStatus   string
	PrescriptionComment  string
}

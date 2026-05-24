package model

type ProductXref struct {
	ID int64

	RefKey    string
	RefValue  string
	ProductID int64
}

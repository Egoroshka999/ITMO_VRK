package model

type Product struct {
	ID int64

	Name                 string
	Description          string
	Category             string
	ImageURL             string
	RequiresPrescription bool
}

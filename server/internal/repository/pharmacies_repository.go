package repository

import (
	"database/sql"

	"github.com/StrelaDevelop/Backend/internal/model"
)

type PharmaciesRepository interface {
	GetAll() ([]model.Pharmacy, error)
	Create(pharmacy *model.Pharmacy) (*model.Pharmacy, error)
	Update(pharmacy *model.Pharmacy) error
	Delete(id int64) error
}

type pharmaciesRepository struct {
	db *sql.DB
}

func NewPharmaciesRepository(db *sql.DB) PharmaciesRepository {
	return &pharmaciesRepository{db: db}
}

func (r *pharmaciesRepository) GetAll() ([]model.Pharmacy, error) {
	query := "SELECT id, name, city, address FROM pharmacies"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pharmacies := []model.Pharmacy{}
	for rows.Next() {
		pharmacy := model.Pharmacy{}
		if err := rows.Scan(&pharmacy.ID, &pharmacy.Name, &pharmacy.City, &pharmacy.Address); err != nil {
			return nil, err
		}
		pharmacies = append(pharmacies, pharmacy)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pharmacies, nil
}

func (r *pharmaciesRepository) Create(pharmacy *model.Pharmacy) (*model.Pharmacy, error) {
	query := "INSERT INTO pharmacies (name, city, address) VALUES ($1, $2, $3) RETURNING id"
	err := r.db.QueryRow(query, pharmacy.Name, pharmacy.City, pharmacy.Address).Scan(&pharmacy.ID)
	if err != nil {
		return nil, err
	}
	return pharmacy, nil
}

func (r *pharmaciesRepository) Update(pharmacy *model.Pharmacy) error {
	query := "UPDATE pharmacies SET name = $1, city = $2, address = $3 WHERE id = $4"
	res, err := r.db.Exec(query, pharmacy.Name, pharmacy.City, pharmacy.Address, pharmacy.ID)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	} else if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *pharmaciesRepository) Delete(id int64) error {
	query := "DELETE FROM pharmacies WHERE id = $1"
	res, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	} else if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

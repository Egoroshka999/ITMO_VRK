package repository

import (
	"database/sql"

	"github.com/StrelaDevelop/Backend/internal/model"
)

type ProductXrefsRepository interface {
	Get(refKey, refValue string) (*model.ProductXref, error)
	Create(xref *model.ProductXref) (*model.ProductXref, error)
}

type productXrefsRepository struct {
	db *sql.DB
}

func NewProductXrefsRepository(db *sql.DB) ProductXrefsRepository {
	return &productXrefsRepository{db: db}
}

func (r *productXrefsRepository) Get(refKey, refValue string) (*model.ProductXref, error) {
	xref := model.ProductXref{}
	query := `SELECT id, product_id, ref_key, ref_value FROM product_xrefs WHERE ref_key = $1 AND ref_value = $2`
	err := r.db.QueryRow(query, refKey, refValue).Scan(&xref.ID, &xref.ProductID, &xref.RefKey, &xref.RefValue)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &xref, nil
}

func (r *productXrefsRepository) Create(xref *model.ProductXref) (*model.ProductXref, error) {
	query := `INSERT INTO product_xrefs (ref_key, ref_value, product_id) VALUES ($1, $2, $3) RETURNING id`
	err := r.db.QueryRow(query, xref.RefKey, xref.RefValue, xref.ProductID).Scan(&xref.ID)
	if err != nil {
		return nil, err
	}
	return xref, nil
}

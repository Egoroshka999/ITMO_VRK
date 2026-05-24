package repository

import (
	"database/sql"

	"github.com/StrelaDevelop/Backend/internal/model"
)

type ListsRepository interface {
	GetProducts(user_id int64, list string) ([]model.Product, error)
	Create(user_id int64, list string, product_id int64) error
	Delete(user_id int64, list string, product_id int64) error
}

type listsRepository struct {
	db *sql.DB
}

func NewListsRepository(db *sql.DB) ListsRepository {
	return &listsRepository{db: db}
}

func (r *listsRepository) GetProducts(user_id int64, list string) ([]model.Product, error) {
	query := "SELECT p.id, p.name, p.description, p.category, p.image_url, p.requires_prescription FROM products p JOIN lists ul ON ul.product_id = p.id WHERE ul.user_id = $1 AND ul.list = $2"
	rows, err := r.db.Query(query, user_id, list)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		product := model.Product{}
		if err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Category, &product.ImageURL, &product.RequiresPrescription); err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil
}

func (r *listsRepository) Create(user_id int64, list string, product_id int64) error {
	query := "INSERT INTO lists (user_id, list, product_id) VALUES ($1, $2, $3)"
	_, err := r.db.Exec(query, user_id, list, product_id)
	return err
}

func (r *listsRepository) Delete(user_id int64, list string, product_id int64) error {
	query := "DELETE FROM lists WHERE id = (SELECT id FROM lists WHERE user_id = $1 AND list = $2 AND product_id = $3 ORDER BY created_at ASC LIMIT 1);"
	res, err := r.db.Exec(query, user_id, list, product_id)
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

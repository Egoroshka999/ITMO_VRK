package repository

import (
	"database/sql"

	"github.com/StrelaDevelop/Backend/internal/model"
)

type ProductsRepository interface {
	GetAll(limit int, offset int, category string, search string) ([]model.Product, error)
	GetByID(id int64) (*model.Product, error)
	Create(product *model.Product) (*model.Product, error)
	Update(product *model.Product) error
	Delete(id int64) error
}

type productsRepository struct {
	db *sql.DB
}

func NewProductsRepository(db *sql.DB) ProductsRepository {
	return &productsRepository{db: db}
}

func (r *productsRepository) GetAll(limit int, offset int, category string, search string) ([]model.Product, error) {
	query := `SELECT id, name, description, category, image_url, requires_prescription
		FROM products
		WHERE ($1 = '' OR category = $1)
		  AND ($2 = '' OR name ILIKE '%' || $2 || '%' OR description ILIKE '%' || $2 || '%')
		ORDER BY id
		LIMIT $3 OFFSET $4`
	rows, err := r.db.Query(query, category, search, limit, offset)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *productsRepository) GetByID(id int64) (*model.Product, error) {
	query := `SELECT id, name, description, category, image_url, requires_prescription FROM products WHERE id = $1`
	product := model.Product{}
	err := r.db.QueryRow(query, id).Scan(&product.ID, &product.Name, &product.Description, &product.Category, &product.ImageURL, &product.RequiresPrescription)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productsRepository) Create(product *model.Product) (*model.Product, error) {
	query := `INSERT INTO products (name, description, category, image_url, requires_prescription) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err := r.db.QueryRow(query, product.Name, product.Description, product.Category, product.ImageURL, product.RequiresPrescription).Scan(&product.ID)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *productsRepository) Update(product *model.Product) error {
	query := `UPDATE products SET name = $1, description = $2, category = $3, image_url = $4, requires_prescription = $5 WHERE id = $6`
	res, err := r.db.Exec(query, product.Name, product.Description, product.Category, product.ImageURL, product.RequiresPrescription, product.ID)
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

func (r *productsRepository) Delete(id int64) error {
	query := "DELETE FROM products WHERE id = $1"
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

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/text/encoding/charmap"
)

type importEntry struct {
	Refs    []importRef   `json:"refs"`
	Product importProduct `json:"product"`
}

type importRef struct {
	RefKey   string `json:"ref_key"`
	RefValue string `json:"ref_value"`
}

type importProduct struct {
	Category             string `json:"category"`
	Name                 string `json:"name"`
	Description          string `json:"description"`
	RequiresPrescription int    `json:"requires_prescription"`
	ImageURL             string `json:"image_url"`
}

type normalizedProduct struct {
	Category             string
	Name                 string
	Description          string
	RequiresPrescription bool
	ImageURL             string
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/import-products <path-to-json>")
	}

	databaseURL := os.Getenv("DATABASE")
	if databaseURL == "" {
		log.Fatal("DATABASE is not set")
	}

	path := os.Args[1]
	entries, err := loadEntries(path)
	if err != nil {
		log.Fatalf("failed to read import file: %v", err)
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	insertedProducts := 0
	updatedProducts := 0
	insertedXrefs := 0

	for _, entry := range entries {
		if strings.TrimSpace(entry.Product.Name) == "" {
			continue
		}

		productID, created, err := upsertProduct(ctx, db, entry)
		if err != nil {
			log.Fatalf("failed to import product %q: %v", entry.Product.Name, err)
		}
		if created {
			insertedProducts++
		} else {
			updatedProducts++
		}

		for _, ref := range sanitizeRefs(entry.Refs) {
			createdXref, err := ensureXref(ctx, db, productID, ref)
			if err != nil {
				log.Fatalf("failed to import xref for %q: %v", entry.Product.Name, err)
			}
			if createdXref {
				insertedXrefs++
			}
		}
	}

	log.Printf(
		"import completed file=%s inserted_products=%d updated_products=%d inserted_xrefs=%d",
		filepath.Base(path),
		insertedProducts,
		updatedProducts,
		insertedXrefs,
	)
}

func loadEntries(path string) ([]importEntry, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	decoded, err := charmap.Windows1251.NewDecoder().Bytes(payload)
	if err != nil {
		return nil, err
	}

	var entries []importEntry
	if err := json.Unmarshal(decoded, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func upsertProduct(ctx context.Context, db *sql.DB, entry importEntry) (int64, bool, error) {
	product := normalizeProduct(entry.Product)
	refs := sanitizeRefs(entry.Refs)

	for _, ref := range refs {
		var existingID int64
		err := db.QueryRowContext(
			ctx,
			`SELECT product_id FROM product_xrefs WHERE ref_key = $1 AND ref_value = $2 LIMIT 1`,
			ref.RefKey,
			ref.RefValue,
		).Scan(&existingID)
		if err == nil {
			_, err = db.ExecContext(
				ctx,
				`UPDATE products
				 SET name = $1, description = $2, category = $3, image_url = $4, requires_prescription = $5
				 WHERE id = $6`,
				product.Name,
				product.Description,
				product.Category,
				product.ImageURL,
				product.RequiresPrescription,
				existingID,
			)
			return existingID, false, err
		}
		if err != nil && err != sql.ErrNoRows {
			return 0, false, err
		}
	}

	var existingID int64
	err := db.QueryRowContext(
		ctx,
		`SELECT id FROM products WHERE name = $1 AND category = $2 LIMIT 1`,
		product.Name,
		product.Category,
	).Scan(&existingID)
	if err == nil {
		_, err = db.ExecContext(
			ctx,
			`UPDATE products
			 SET description = $1, image_url = $2, requires_prescription = $3
			 WHERE id = $4`,
			product.Description,
			product.ImageURL,
			product.RequiresPrescription,
			existingID,
		)
		return existingID, false, err
	}
	if err != nil && err != sql.ErrNoRows {
		return 0, false, err
	}

	var newID int64
	err = db.QueryRowContext(
		ctx,
		`INSERT INTO products (name, description, category, image_url, requires_prescription)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		product.Name,
		product.Description,
		product.Category,
		product.ImageURL,
		product.RequiresPrescription,
	).Scan(&newID)
	if err != nil {
		return 0, false, err
	}
	return newID, true, nil
}

func ensureXref(ctx context.Context, db *sql.DB, productID int64, ref importRef) (bool, error) {
	var existingID int64
	err := db.QueryRowContext(
		ctx,
		`SELECT id FROM product_xrefs WHERE ref_key = $1 AND ref_value = $2 LIMIT 1`,
		ref.RefKey,
		ref.RefValue,
	).Scan(&existingID)
	if err == nil {
		_, err = db.ExecContext(
			ctx,
			`UPDATE product_xrefs SET product_id = $1 WHERE id = $2`,
			productID,
			existingID,
		)
		return false, err
	}
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}

	_, err = db.ExecContext(
		ctx,
		`INSERT INTO product_xrefs (ref_key, ref_value, product_id) VALUES ($1, $2, $3)`,
		ref.RefKey,
		ref.RefValue,
		productID,
	)
	return true, err
}

func sanitizeRefs(refs []importRef) []importRef {
	unique := make(map[string]importRef)
	for _, ref := range refs {
		key := strings.TrimSpace(ref.RefKey)
		value := strings.TrimSpace(ref.RefValue)
		if key == "" || value == "" {
			continue
		}
		compound := fmt.Sprintf("%s::%s", key, value)
		unique[compound] = importRef{RefKey: key, RefValue: value}
	}

	result := make([]importRef, 0, len(unique))
	for _, ref := range unique {
		result = append(result, ref)
	}
	return result
}

func normalizeProduct(src importProduct) normalizedProduct {
	name := cleanText(src.Name)
	description := cleanText(src.Description)
	if description == "" {
		description = name
	}

	category := normalizeCategory(cleanText(src.Category), name)
	imageURL := strings.TrimSpace(src.ImageURL)
	if imageURL == "" {
		imageURL = "https://placehold.co/600x600/1a1c1e/9fe870?text=Strela"
	}

	return normalizedProduct{
		Category:             category,
		Name:                 name,
		Description:          description,
		RequiresPrescription: src.RequiresPrescription == 1,
		ImageURL:             imageURL,
	}
}

func cleanText(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Join(strings.Fields(value), " ")
	return value
}

func normalizeCategory(raw string, name string) string {
	value := strings.ToLower(raw + " " + name)

	switch {
	case strings.Contains(value, "витамин"), strings.Contains(value, "омега"), strings.Contains(value, "магний"), strings.Contains(value, "бад"):
		return "Витамины"
	case strings.Contains(value, "щетк"), strings.Contains(value, "паста"), strings.Contains(value, "мыло"), strings.Contains(value, "шампунь"), strings.Contains(value, "гиги"), strings.Contains(value, "проклад"), strings.Contains(value, "пеленк"):
		return "Гигиена"
	case strings.Contains(value, "крем"), strings.Contains(value, "сыворот"), strings.Contains(value, "патч"), strings.Contains(value, "маск"), strings.Contains(value, "косм"), strings.Contains(value, "уход"), strings.Contains(value, "спрей-пена"):
		return "Уход за кожей"
	case strings.Contains(value, "термом"), strings.Contains(value, "ингалят"), strings.Contains(value, "небулай"), strings.Contains(value, "тонометр"), strings.Contains(value, "тест"), strings.Contains(value, "аптечк"), strings.Contains(value, "бинт"), strings.Contains(value, "повязк"):
		return "Медицинские приборы"
	case strings.Contains(value, "дет"), strings.Contains(value, "малыш"), strings.Contains(value, "педи"), strings.Contains(value, "baby"):
		return "Товары для детей"
	default:
		return "Лекарства"
	}
}

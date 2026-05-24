package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/StrelaDevelop/Backend/internal/model"
)

type OrdersRepository interface {
	Create(order *model.Order, items []model.OrderItem) (*model.Order, error)
	CreateFromCart(order *model.Order) (*model.Order, error)
	GetByID(id int64) (*model.Order, error)
	GetByUser(userID int64) ([]model.Order, error)
	GetActiveByUser(userID int64) ([]model.Order, error)
	UpdateStatus(orderID int64, status string) (*model.Order, error)
	Complete(orderID int64) (*model.Order, error)
}

type ordersRepository struct {
	db *sql.DB
}

func NewOrdersRepository(db *sql.DB) OrdersRepository {
	return &ordersRepository{db: db}
}

func (r *ordersRepository) Create(order *model.Order, items []model.OrderItem) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	created, err := insertOrderWithItems(tx, order, items)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(created.ID)
}

func (r *ordersRepository) CreateFromCart(order *model.Order) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
		SELECT
			l.product_id,
			p.name,
			p.requires_prescription,
			COUNT(*)::int AS quantity
		FROM lists l
		JOIN products p ON p.id = l.product_id
		WHERE l.user_id = $1 AND l.list = 'cart'
		GROUP BY l.product_id, p.name, p.requires_prescription
		ORDER BY p.name
	`, order.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.OrderItem{}
	hasPrescriptionItems := false
	for rows.Next() {
		item := model.OrderItem{UnitAmount: 6900}
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.RequiresPrescription, &item.Quantity); err != nil {
			return nil, err
		}
		if item.RequiresPrescription {
			hasPrescriptionItems = true
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, sql.ErrNoRows
	}

	approvedIdentity := false
	if hasPrescriptionItems {
		if err := tx.QueryRow(`
			SELECT EXISTS (
				SELECT 1
				FROM user_identity_verifications
				WHERE user_id = $1 AND status = 'approved'
			)
		`, order.UserID).Scan(&approvedIdentity); err != nil {
			return nil, err
		}
	}
	for i := range items {
		fillPrescriptionDefaults(&items[i], approvedIdentity)
		if items[i].PrescriptionStatus == "rejected" {
			order.Status = "rejected"
		}
	}

	created, err := insertOrderWithItems(tx, order, items)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec("DELETE FROM lists WHERE user_id = $1 AND list = 'cart'", order.UserID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(created.ID)
}

func insertOrderWithItems(tx *sql.Tx, order *model.Order, items []model.OrderItem) (*model.Order, error) {
	order.TotalAmount = 0
	for i := range items {
		if items[i].Quantity <= 0 {
			items[i].Quantity = 1
		}
		if items[i].UnitAmount <= 0 {
			items[i].UnitAmount = 6900
		}
		items[i].LineAmount = items[i].UnitAmount * int64(items[i].Quantity)
		order.TotalAmount += items[i].LineAmount
	}

	err := tx.QueryRow(`
		INSERT INTO orders (
			user_id,
			pharmacy_id,
			pharmacy_name,
			pharmacy_address,
			status,
			total_amount
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`,
		order.UserID,
		order.PharmacyID,
		order.PharmacyName,
		order.PharmacyAddress,
		order.Status,
		order.TotalAmount,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, err
	}

	for i := range items {
		items[i].OrderID = order.ID
		if err := insertOrderItem(tx, &items[i]); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func insertOrderItem(tx *sql.Tx, item *model.OrderItem) error {
	return tx.QueryRow(`
		INSERT INTO order_items (
			order_id,
			product_id,
			quantity,
			unit_amount,
			prescription_status,
			prescription_comment
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`,
		item.OrderID,
		item.ProductID,
		item.Quantity,
		item.UnitAmount,
		item.PrescriptionStatus,
		item.PrescriptionComment,
	).Scan(&item.ID)
}

func (r *ordersRepository) GetByID(id int64) (*model.Order, error) {
	orders, err := r.list("WHERE o.id = $1", id)
	if err != nil || len(orders) == 0 {
		return nil, err
	}
	return &orders[0], nil
}

func (r *ordersRepository) GetByUser(userID int64) ([]model.Order, error) {
	return r.list("WHERE o.user_id = $1 ORDER BY o.created_at DESC, o.id DESC", userID)
}

func (r *ordersRepository) GetActiveByUser(userID int64) ([]model.Order, error) {
	return r.list("WHERE o.user_id = $1 AND o.status NOT IN ('completed', 'cancelled', 'rejected') ORDER BY o.created_at DESC, o.id DESC", userID)
}

func (r *ordersRepository) UpdateStatus(orderID int64, status string) (*model.Order, error) {
	res, err := r.db.Exec("UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2", status, orderID)
	if err != nil {
		return nil, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, sql.ErrNoRows
	}
	return r.GetByID(orderID)
}

func (r *ordersRepository) Complete(orderID int64) (*model.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	order, err := scanOrderForUpdate(tx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == "completed" {
		return order, tx.Commit()
	}

	if _, err := tx.Exec("UPDATE orders SET status = 'completed', updated_at = NOW() WHERE id = $1", orderID); err != nil {
		return nil, err
	}

	summary := orderSummary(order.Items)
	_, err = tx.Exec(
		`INSERT INTO purchase_history (
			user_id,
			pharmacy_id,
			pharmacy_name,
			pharmacy_address,
			summary,
			status,
			item_count,
			total_amount
		) VALUES ($1, $2, $3, $4, $5, 'completed', $6, $7)`,
		order.UserID,
		order.PharmacyID,
		order.PharmacyName,
		order.PharmacyAddress,
		summary,
		len(order.Items),
		order.TotalAmount,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(orderID)
}

func (r *ordersRepository) list(where string, args ...any) ([]model.Order, error) {
	query := `
		SELECT
			o.id,
			o.user_id,
			o.pharmacy_id,
			o.pharmacy_name,
			o.pharmacy_address,
			o.status,
			o.total_amount,
			o.created_at,
			o.updated_at,
			oi.id,
			oi.product_id,
			p.name,
			p.requires_prescription,
			oi.quantity,
			oi.unit_amount,
			oi.prescription_status,
			oi.prescription_comment
		FROM orders o
		JOIN order_items oi ON oi.order_id = o.id
		JOIN products p ON p.id = oi.product_id
		` + where + `
	`
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanOrders(rows)
}

func scanOrderForUpdate(tx *sql.Tx, orderID int64) (*model.Order, error) {
	rows, err := tx.Query(`
		SELECT
			o.id,
			o.user_id,
			o.pharmacy_id,
			o.pharmacy_name,
			o.pharmacy_address,
			o.status,
			o.total_amount,
			o.created_at,
			o.updated_at,
			oi.id,
			oi.product_id,
			p.name,
			p.requires_prescription,
			oi.quantity,
			oi.unit_amount,
			oi.prescription_status,
			oi.prescription_comment
		FROM orders o
		JOIN order_items oi ON oi.order_id = o.id
		JOIN products p ON p.id = oi.product_id
		WHERE o.id = $1
		ORDER BY oi.id
		FOR UPDATE OF o
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders, err := scanOrders(rows)
	if err != nil {
		return nil, err
	}
	if len(orders) == 0 {
		return nil, sql.ErrNoRows
	}
	return &orders[0], nil
}

type orderRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanOrders(rows orderRows) ([]model.Order, error) {
	byID := map[int64]int{}
	orders := []model.Order{}
	for rows.Next() {
		order := model.Order{}
		item := model.OrderItem{}
		var pharmacyID sql.NullInt64
		if err := rows.Scan(
			&order.ID,
			&order.UserID,
			&pharmacyID,
			&order.PharmacyName,
			&order.PharmacyAddress,
			&order.Status,
			&order.TotalAmount,
			&order.CreatedAt,
			&order.UpdatedAt,
			&item.ID,
			&item.ProductID,
			&item.ProductName,
			&item.RequiresPrescription,
			&item.Quantity,
			&item.UnitAmount,
			&item.PrescriptionStatus,
			&item.PrescriptionComment,
		); err != nil {
			return nil, err
		}
		if pharmacyID.Valid {
			order.PharmacyID = &pharmacyID.Int64
		}
		item.OrderID = order.ID
		item.LineAmount = item.UnitAmount * int64(item.Quantity)

		index, ok := byID[order.ID]
		if !ok {
			orders = append(orders, order)
			index = len(orders) - 1
			byID[order.ID] = index
		}
		orders[index].Items = append(orders[index].Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}

func fillPrescriptionDefaults(item *model.OrderItem, identityApproved bool) {
	if item.RequiresPrescription {
		item.PrescriptionStatus = "pending"
		item.PrescriptionComment = "Нужно проверить электронный или бумажный рецепт при выдаче"
		if !identityApproved {
			item.PrescriptionStatus = "rejected"
			item.PrescriptionComment = "Для рецептурного заказа необходимо пройти идентификацию"
		}
		return
	}
	item.PrescriptionStatus = "not_required"
	item.PrescriptionComment = "Рецепт для этого препарата не требуется"
}

func orderSummary(items []model.OrderItem) string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		if item.Quantity > 1 {
			names = append(names, fmt.Sprintf("%s x%d", item.ProductName, item.Quantity))
		} else {
			names = append(names, item.ProductName)
		}
	}
	if len(names) == 0 {
		return "Заказ"
	}
	if len(names) > 3 {
		return strings.Join(names[:3], ", ") + "..."
	}
	return strings.Join(names, ", ")
}

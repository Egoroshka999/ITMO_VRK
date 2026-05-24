package repository

import (
	"database/sql"

	"github.com/StrelaDevelop/Backend/internal/model"
)

type UsersRepository interface {
	GetById(id int64) (*model.User, error)
	GetByLogin(login string) (*model.User, error)
	Create(user *model.User) (*model.User, error)
	UpdateProfile(userID int64, name, phone, email string) (*model.User, error)
	UpdatePasswordHash(userID int64, passwordHash string) error
	SetFaceEnrolled(userID int64, enrolledAt sql.NullTime) error
	ChangeBalance(userID int64, changedByUserID int64, delta int64, reason string) (*model.LoyaltyPointsChange, error)
	GetBalanceHistory(userID int64) ([]model.LoyaltyPointsChange, error)
	GetPurchaseHistory(userID int64) ([]model.PurchaseHistoryEntry, error)
	CreateIdentityVerification(v *model.IdentityVerification) (*model.IdentityVerification, error)
	GetLatestIdentityVerification(userID int64) (*model.IdentityVerification, error)
	HasApprovedIdentity(userID int64) (bool, error)
	UpdateIdentityVerificationStatus(id int64, status string, reviewComment string) (*model.IdentityVerification, error)
}

type usersRepository struct {
	db *sql.DB
}

func NewUsersRepository(db *sql.DB) UsersRepository {
	return &usersRepository{db: db}
}

func (r *usersRepository) GetById(id int64) (*model.User, error) {
	user := model.User{}
	var faceEnrolledAt sql.NullTime
	query := "SELECT id, is_admin, name, phone, email, password_hash, balance, face_enrolled_at, created_at FROM users WHERE id = $1"
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.IsAdmin, &user.Name, &user.Phone, &user.Email, &user.PasswordHash, &user.Balance, &faceEnrolledAt, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if faceEnrolledAt.Valid {
		user.FaceEnrolledAt = &faceEnrolledAt.Time
	}
	return &user, nil
}

func (r *usersRepository) GetByLogin(login string) (*model.User, error) {
	user := model.User{}
	var faceEnrolledAt sql.NullTime
	query := "SELECT id, is_admin, name, phone, email, password_hash, balance, face_enrolled_at, created_at FROM users WHERE email = $1 OR phone = $2"
	err := r.db.QueryRow(query, login, login).Scan(&user.ID, &user.IsAdmin, &user.Name, &user.Phone, &user.Email, &user.PasswordHash, &user.Balance, &faceEnrolledAt, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if faceEnrolledAt.Valid {
		user.FaceEnrolledAt = &faceEnrolledAt.Time
	}
	return &user, nil
}

func (r *usersRepository) Create(user *model.User) (*model.User, error) {
	query := "INSERT INTO users (name, phone, email, password_hash) VALUES ($1, $2, $3, $4) RETURNING id"
	err := r.db.QueryRow(query, user.Name, user.Phone, user.Email, user.PasswordHash).Scan(&user.ID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *usersRepository) UpdateProfile(userID int64, name, phone, email string) (*model.User, error) {
	query := `
		UPDATE users
		SET name = $1, phone = $2, email = $3
		WHERE id = $4
		RETURNING id, is_admin, name, phone, email, password_hash, balance, face_enrolled_at, created_at
	`

	user := model.User{}
	var faceEnrolledAt sql.NullTime
	err := r.db.QueryRow(query, name, phone, email, userID).Scan(
		&user.ID,
		&user.IsAdmin,
		&user.Name,
		&user.Phone,
		&user.Email,
		&user.PasswordHash,
		&user.Balance,
		&faceEnrolledAt,
		&user.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if faceEnrolledAt.Valid {
		user.FaceEnrolledAt = &faceEnrolledAt.Time
	}
	return &user, nil
}

func (r *usersRepository) UpdatePasswordHash(userID int64, passwordHash string) error {
	result, err := r.db.Exec("UPDATE users SET password_hash = $1 WHERE id = $2", passwordHash, userID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *usersRepository) SetFaceEnrolled(userID int64, enrolledAt sql.NullTime) error {
	_, err := r.db.Exec("UPDATE users SET face_enrolled_at = $1 WHERE id = $2", enrolledAt, userID)
	return err
}

func (r *usersRepository) ChangeBalance(userID int64, changedByUserID int64, delta int64, reason string) (*model.LoyaltyPointsChange, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var balanceBefore int64
	err = tx.QueryRow("SELECT balance FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&balanceBefore)
	if err != nil {
		return nil, err
	}

	balanceAfter := balanceBefore + delta
	if balanceAfter < 0 {
		return nil, ErrNegativeBalance
	}

	_, err = tx.Exec("UPDATE users SET balance = $1 WHERE id = $2", balanceAfter, userID)
	if err != nil {
		return nil, err
	}

	change := model.LoyaltyPointsChange{
		UserID:          userID,
		ChangedByUserID: &changedByUserID,
		Delta:           delta,
		BalanceBefore:   balanceBefore,
		BalanceAfter:    balanceAfter,
		Reason:          reason,
	}

	query := `
		INSERT INTO loyalty_point_transactions (user_id, changed_by_user_id, delta, balance_before, balance_after, reason)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	err = tx.QueryRow(query, change.UserID, change.ChangedByUserID, change.Delta, change.BalanceBefore, change.BalanceAfter, change.Reason).Scan(&change.ID, &change.CreatedAt)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &change, nil
}

func (r *usersRepository) GetBalanceHistory(userID int64) ([]model.LoyaltyPointsChange, error) {
	query := `
		SELECT
			t.id,
			t.user_id,
			t.changed_by_user_id,
			actor.name,
			t.delta,
			t.balance_before,
			t.balance_after,
			t.reason,
			t.created_at
		FROM loyalty_point_transactions t
		LEFT JOIN users actor ON actor.id = t.changed_by_user_id
		WHERE t.user_id = $1
		ORDER BY t.created_at DESC, t.id DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	changes := []model.LoyaltyPointsChange{}
	for rows.Next() {
		change := model.LoyaltyPointsChange{}
		var changedByUserID sql.NullInt64
		var changedByUserName sql.NullString
		if err := rows.Scan(
			&change.ID,
			&change.UserID,
			&changedByUserID,
			&changedByUserName,
			&change.Delta,
			&change.BalanceBefore,
			&change.BalanceAfter,
			&change.Reason,
			&change.CreatedAt,
		); err != nil {
			return nil, err
		}
		if changedByUserID.Valid {
			change.ChangedByUserID = &changedByUserID.Int64
		}
		if changedByUserName.Valid {
			change.ChangedByUserName = &changedByUserName.String
		}
		changes = append(changes, change)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return changes, nil
}

func (r *usersRepository) GetPurchaseHistory(userID int64) ([]model.PurchaseHistoryEntry, error) {
	query := `
		SELECT
			id,
			user_id,
			pharmacy_id,
			pharmacy_name,
			pharmacy_address,
			summary,
			status,
			item_count,
			total_amount,
			purchased_at,
			created_at
		FROM purchase_history
		WHERE user_id = $1
		ORDER BY purchased_at DESC, id DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	history := []model.PurchaseHistoryEntry{}
	for rows.Next() {
		entry := model.PurchaseHistoryEntry{}
		var pharmacyID sql.NullInt64
		if err := rows.Scan(
			&entry.ID,
			&entry.UserID,
			&pharmacyID,
			&entry.PharmacyName,
			&entry.PharmacyAddress,
			&entry.Summary,
			&entry.Status,
			&entry.ItemCount,
			&entry.TotalAmount,
			&entry.PurchasedAt,
			&entry.CreatedAt,
		); err != nil {
			return nil, err
		}
		if pharmacyID.Valid {
			entry.PharmacyID = &pharmacyID.Int64
		}
		history = append(history, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return history, nil
}

func (r *usersRepository) CreateIdentityVerification(v *model.IdentityVerification) (*model.IdentityVerification, error) {
	query := `
		INSERT INTO user_identity_verifications (
			user_id,
			document_series_hash,
			document_number_hash,
			encrypted_payload,
			passport_photo_ref,
			face_photo_ref,
			status,
			review_comment
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		v.UserID,
		v.DocumentSeriesHash,
		v.DocumentNumberHash,
		v.EncryptedPayload,
		v.PassportPhotoRef,
		v.FacePhotoRef,
		v.Status,
		v.ReviewComment,
	).Scan(&v.ID, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (r *usersRepository) GetLatestIdentityVerification(userID int64) (*model.IdentityVerification, error) {
	query := `
		SELECT
			id,
			user_id,
			document_series_hash,
			document_number_hash,
			encrypted_payload,
			passport_photo_ref,
			face_photo_ref,
			status,
			review_comment,
			created_at,
			updated_at
		FROM user_identity_verifications
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	`
	v := model.IdentityVerification{}
	err := r.db.QueryRow(query, userID).Scan(
		&v.ID,
		&v.UserID,
		&v.DocumentSeriesHash,
		&v.DocumentNumberHash,
		&v.EncryptedPayload,
		&v.PassportPhotoRef,
		&v.FacePhotoRef,
		&v.Status,
		&v.ReviewComment,
		&v.CreatedAt,
		&v.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *usersRepository) HasApprovedIdentity(userID int64) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM user_identity_verifications
			WHERE user_id = $1 AND status = 'approved'
		)
	`
	var exists bool
	err := r.db.QueryRow(query, userID).Scan(&exists)
	return exists, err
}

func (r *usersRepository) UpdateIdentityVerificationStatus(id int64, status string, reviewComment string) (*model.IdentityVerification, error) {
	query := `
		UPDATE user_identity_verifications
		SET status = $1, review_comment = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING
			id,
			user_id,
			document_series_hash,
			document_number_hash,
			encrypted_payload,
			passport_photo_ref,
			face_photo_ref,
			status,
			review_comment,
			created_at,
			updated_at
	`
	v := model.IdentityVerification{}
	err := r.db.QueryRow(query, status, reviewComment, id).Scan(
		&v.ID,
		&v.UserID,
		&v.DocumentSeriesHash,
		&v.DocumentNumberHash,
		&v.EncryptedPayload,
		&v.PassportPhotoRef,
		&v.FacePhotoRef,
		&v.Status,
		&v.ReviewComment,
		&v.CreatedAt,
		&v.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &v, nil
}

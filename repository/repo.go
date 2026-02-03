package repository

import (
	"database/sql"
	"encoding/json"
	"oolio-assignment/models"
)

type Repo interface {
	ListProducts() ([]models.Product, error)
	GetProduct(id string) (models.Product, error)
	CreateOrder(order models.Order) error
	GetCouponFileCount(code string) (int, error)
	UpsertCoupon(code string, fileID int) error
	CountCoupons() (int, error)
}

type PostgresRepo struct {
	db *sql.DB
}

func NewPostgresRepo(db *sql.DB) *PostgresRepo {
	return &PostgresRepo{db: db}
}

func (r *PostgresRepo) ListProducts() ([]models.Product, error) {
	rows, err := r.db.Query("SELECT id, name, price, category FROM products")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Category); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *PostgresRepo) GetProduct(id string) (models.Product, error) {
	var p models.Product
	err := r.db.QueryRow("SELECT id, name, price, category FROM products WHERE id = $1", id).Scan(&p.ID, &p.Name, &p.Price, &p.Category)
	return p, err
}

func (r *PostgresRepo) CreateOrder(order models.Order) error {
	itemsJSON, err := json.Marshal(order.Items)
	if err != nil {
		return err
	}

	_, err = r.db.Exec("INSERT INTO orders (id, items, coupon_code) VALUES ($1, $2, $3)",
		order.ID, itemsJSON, order.CouponCode)
	return err
}

func (r *PostgresRepo) GetCouponFileCount(code string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(DISTINCT file_id) FROM coupons WHERE code = $1", code).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *PostgresRepo) UpsertCoupon(code string, fileID int) error {
	_, err := r.db.Exec("INSERT INTO coupons (code, file_id) VALUES ($1, $2) ON CONFLICT (code, file_id) DO NOTHING", code, fileID)
	return err
}

func (r *PostgresRepo) CountCoupons() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(1) FROM coupons").Scan(&count)
	return count, err
}

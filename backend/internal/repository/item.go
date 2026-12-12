package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
)

// 商品を読むクエリの共通部分。画像は有無だけを見て、本体は読まない。
const (
	itemColumns = `i.id, i.title, i.description, i.price, i.status, i.created_at,
		u.id, u.display_name, (im.item_id IS NOT NULL),
		(SELECT COUNT(*) FROM likes l WHERE l.item_id = i.id)`
	itemJoins = ` JOIN users u ON u.id = i.seller_id
		LEFT JOIN item_images im ON im.item_id = i.id`
)

type ItemRepository struct {
	db *sql.DB
}

func NewItemRepository(db *sql.DB) *ItemRepository {
	return &ItemRepository{db: db}
}

// Create は商品と(あれば)画像を1つのトランザクションで保存し、ID と作成日時を item に書き戻す。
func (r *ItemRepository) Create(ctx context.Context, item *model.Item, image *model.Image) error {
	createdAt := time.Now().UTC().Truncate(time.Microsecond)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // Commit 後は何もしない

	res, err := tx.ExecContext(ctx,
		`INSERT INTO items (seller_id, title, description, price, status, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		item.Seller.ID, item.Title, item.Description, item.Price, model.ItemOnSale, createdAt)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	if image != nil {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO item_images (item_id, content_type, data) VALUES (?, ?, ?)`,
			id, image.ContentType, image.Data)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	item.ID = id
	item.Status = model.ItemOnSale
	item.HasImage = image != nil
	item.CreatedAt = createdAt
	return nil
}

// ItemFilter は List の絞り込み条件。ゼロ値の項目は条件に使わない。
type ItemFilter struct {
	Query    string // タイトルか説明に含まれる文字列
	SellerID int64
	Limit    int
}

// List は条件に合う商品を新しい順に返す。
func (r *ItemRepository) List(ctx context.Context, f ItemFilter) ([]model.Item, error) {
	var where []string
	var args []any
	if f.Query != "" {
		pattern := "%" + escapeLike(f.Query) + "%"
		where = append(where, `(i.title LIKE ? OR i.description LIKE ?)`)
		args = append(args, pattern, pattern)
	}
	if f.SellerID != 0 {
		where = append(where, `i.seller_id = ?`)
		args = append(args, f.SellerID)
	}

	query := `SELECT ` + itemColumns + ` FROM items i` + itemJoins
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, ` AND `)
	}
	query += ` ORDER BY i.created_at DESC, i.id DESC LIMIT ?`
	args = append(args, f.Limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.Item{}
	for rows.Next() {
		var item model.Item
		if err := rows.Scan(itemDest(&item)...); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *ItemRepository) FindByID(ctx context.Context, id int64) (*model.Item, error) {
	var item model.Item
	err := r.db.QueryRowContext(ctx,
		`SELECT `+itemColumns+` FROM items i`+itemJoins+` WHERE i.id = ?`, id).
		Scan(itemDest(&item)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ItemRepository) FindImage(ctx context.Context, itemID int64) (*model.Image, error) {
	var image model.Image
	err := r.db.QueryRowContext(ctx,
		`SELECT content_type, data FROM item_images WHERE item_id = ?`, itemID).
		Scan(&image.ContentType, &image.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &image, nil
}

// Purchase は商品を売り切れにし、購入の記録を作る。
//
// 行をロックしてから状態を確かめるので、同時に2人が購入しても成立するのは1人だけ。
// 自分の商品なら model.ErrOwnItem、売り切れなら model.ErrSoldOut を返す。
func (r *ItemRepository) Purchase(ctx context.Context, itemID, buyerID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // Commit 後は何もしない

	var sellerID int64
	var status model.ItemStatus
	var price int
	err = tx.QueryRowContext(ctx,
		`SELECT seller_id, status, price FROM items WHERE id = ? FOR UPDATE`, itemID).
		Scan(&sellerID, &status, &price)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNotFound
	}
	if err != nil {
		return err
	}
	if sellerID == buyerID {
		return model.ErrOwnItem
	}
	if status != model.ItemOnSale {
		return model.ErrSoldOut
	}

	if _, err := tx.ExecContext(ctx, `UPDATE items SET status = ? WHERE id = ?`, model.ItemSold, itemID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO purchases (item_id, buyer_id, price, created_at) VALUES (?, ?, ?, ?)`,
		itemID, buyerID, price, time.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		return err
	}
	return tx.Commit()
}

// ListPurchases は buyerID が購入した商品を新しい順に返す。
func (r *ItemRepository) ListPurchases(ctx context.Context, buyerID int64, limit int) ([]model.Purchase, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT p.id, p.price, p.created_at, `+itemColumns+`
		FROM purchases p JOIN items i ON i.id = p.item_id`+itemJoins+`
		WHERE p.buyer_id = ?
		ORDER BY p.created_at DESC, p.id DESC LIMIT ?`, buyerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	purchases := []model.Purchase{}
	for rows.Next() {
		var p model.Purchase
		dest := append([]any{&p.ID, &p.Price, &p.PurchasedAt}, itemDest(&p.Item)...)
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		purchases = append(purchases, p)
	}
	return purchases, rows.Err()
}

// Like は userID のいいねを付ける。既に付いていれば何もしない。
func (r *ItemRepository) Like(ctx context.Context, userID, itemID int64) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT IGNORE INTO likes (user_id, item_id, created_at) VALUES (?, ?, ?)`,
		userID, itemID, time.Now().UTC().Truncate(time.Microsecond))
	return err
}

// Unlike は userID のいいねを外す。付いていなければ何もしない。
func (r *ItemRepository) Unlike(ctx context.Context, userID, itemID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM likes WHERE user_id = ? AND item_id = ?`, userID, itemID)
	return err
}

func (r *ItemRepository) IsLiked(ctx context.Context, userID, itemID int64) (bool, error) {
	var liked bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM likes WHERE user_id = ? AND item_id = ?)`, userID, itemID).Scan(&liked)
	return liked, err
}

// ListLiked は userID がいいねした商品を、いいねの新しい順に返す。
func (r *ItemRepository) ListLiked(ctx context.Context, userID int64, limit int) ([]model.Item, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+itemColumns+` FROM likes lk JOIN items i ON i.id = lk.item_id`+itemJoins+`
		WHERE lk.user_id = ?
		ORDER BY lk.created_at DESC, i.id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.Item{}
	for rows.Next() {
		var item model.Item
		if err := rows.Scan(itemDest(&item)...); err != nil {
			return nil, err
		}
		item.LikedByMe = true
		items = append(items, item)
	}
	return items, rows.Err()
}

// itemDest は itemColumns の並びに対応する Scan 先を返す。
func itemDest(item *model.Item) []any {
	return []any{
		&item.ID, &item.Title, &item.Description, &item.Price, &item.Status, &item.CreatedAt,
		&item.Seller.ID, &item.Seller.DisplayName, &item.HasImage, &item.LikeCount,
	}
}

// escapeLike は LIKE のワイルドカードを文字として扱えるようにエスケープする。
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

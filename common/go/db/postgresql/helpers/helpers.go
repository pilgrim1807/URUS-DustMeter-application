package helpers

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jinzhu/gorm"
	"github.com/jmoiron/sqlx"
)

type contextKey string

const (
	txContextKey     contextKey = "txContextKey"
	gormTxContextKey contextKey = "gormTxContextKey"
)

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

// WithTx allows to handle a set of queries within single transaction with simple closure
func WithTx(ctx context.Context, db *sqlx.DB, fn func(ctx context.Context, tx *sqlx.Tx) error) error {
	if tx, ok := ctx.Value(txContextKey).(*sqlx.Tx); ok {
		return fn(ctx, tx)
	}

	newTx := db.MustBegin()

	err := fn(context.WithValue(ctx, txContextKey, newTx), newTx)
	if err != nil {
		newTx.Rollback()
		return err
	}

	return newTx.Commit()
}

// WithGormTx is the same as WithTx but for Gorm
func WithGormTx(ctx context.Context, db *gorm.DB, fn func(ctx context.Context, tx *gorm.DB) error) error {
	if tx, ok := ctx.Value(gormTxContextKey).(*gorm.DB); ok {
		return fn(ctx, tx)
	}

	newTx := db.Begin()
	if newTx.Error != nil {
		return newTx.Error
	}

	err := fn(context.WithValue(ctx, gormTxContextKey, newTx), newTx)
	if err != nil {
		newTx.Rollback()
		return err
	}

	return newTx.Commit().Error
}

// Intersects generates postgres intersection operator (&&)
type Intersects struct {
	Field    string
	Interval interface{}
}

// ToSql ...
func (p *Intersects) ToSql() (string, []interface{}, error) {
	return fmt.Sprintf("%s && ?", p.Field), []interface{}{p.Interval}, nil
}

// Contains generates postgres conainment operator (@>)
type Contains struct {
	Field string
	Value interface{}
	Cast  string
}

// ToSql ...
func (p Contains) ToSql() (string, []interface{}, error) {
	cast := ""
	if p.Cast != "" {
		cast = " :: " + p.Cast
	}
	return fmt.Sprintf("%s @> ?%s", p.Field, cast), []interface{}{p.Value}, nil
}

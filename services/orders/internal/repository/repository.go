package repository

import (
	"LyceumGo/pkg/logger"
	"LyceumGo/services/orders/internal/models"
	"context"
	"database/sql"
	"fmt"

	sq "github.com/Masterminds/squirrel"
)

//	type databaseMap struct {
//		database map[string]*models.Order
//		mux      sync.RWMutex
//		counter  int
//	}
type Database struct {
	db *sql.DB
}

func NewDatabase(db *sql.DB) *Database {
	return &Database{
		db: db,
	}
}

type Repository interface {
	Get(ctx context.Context, id string) (*models.Order, error)
	Create(ctx context.Context, order *models.Order) error
	Delete(ctx context.Context, order *models.Order) error
	Update(ctx context.Context, order *models.Order) error
	List(ctx context.Context) ([]*models.Order, error)
}

func (db *Database) Create(ctx context.Context, order *models.Order) error {
	log := logger.FromLogger(ctx)
	query, args, err := sq.Insert("orders").
		Columns("item", "quantity").
		Values(order.Item, order.Quantity).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		log.Info("error while creating order")
		return fmt.Errorf("error while creating order: %w", err)
	}
	if err := db.db.QueryRow(query, args...).Scan(&order.Id); err != nil {
		log.Info("error while creating order")
		return fmt.Errorf("error while creating order: %w", err)
	}
	return nil
}

func (db *Database) Delete(ctx context.Context, id string) error {
	log := logger.FromLogger(ctx)
	_, _, err := sq.Delete("orders").Where(sq.Eq{"id": id}).PlaceholderFormat(sq.Dollar).ToSql()

	if err != nil {
		log.Info("error while deleting order")
		return fmt.Errorf("error while deleting order: %w", err)
	}
	return nil
}

func (db *Database) Update(ctx context.Context, order *models.Order) error {
	log := logger.FromLogger(ctx)
	query, args, err := sq.Update("orders").
		Where(sq.Eq{"id": order.Id}).
		PlaceholderFormat(sq.Dollar).
		Suffix("RETURNING id").ToSql()

	if err != nil {
		log.Info("error while updating order")
		return fmt.Errorf("error while updating order: %w", err)
	}
	if err := db.db.QueryRow(query, args...).Scan(&order.Id); err != nil {
		log.Info("error while updating order")
		return fmt.Errorf("error while updating order: %w", err)
	}
	return nil
}
func (db *Database) List(ctx context.Context) ([]*models.Order, error) {
	log := logger.FromLogger(ctx)
	_, _, err := sq.Select("*").From("orders").ToSql()
	if err != nil {
		log.Info("error while listing order")
		return nil, fmt.Errorf("error while listing order: %w", err)
	}
	return []*models.Order{}, nil
}

func (db *Database) Get(ctx context.Context, id string) error {
	log := logger.FromLogger(ctx)

	query, args, err := sq.Select("*").From("orders").Where(sq.Eq{"id": id}).PlaceholderFormat(sq.Dollar).Suffix("RETURNING id").ToSql()
	if err != nil {
		log.Info("error while getting order")
		return fmt.Errorf("error while getting order: %w", err)
	}
	if err := db.db.QueryRow(query, args...).Scan(id); err != nil {
		log.Info("error while getting order")
		return fmt.Errorf("error while getting order: %w", err)
	}
	return nil
}

//
//type DatabaseMap interface {
//	Get(id string) (*models.Order, error)
//	Create(order *models.Order)
//	Delete(id string) error
//	Update(order *models.Order) error
//	List() ([]*models.Order, error)
//}
//
//func NewDatabaseMap() DatabaseMap {
//	return &databaseMap{
//		database: make(map[string]*models.Order),
//		mux:      sync.RWMutex{},
//		counter:  0,
//	}
//}
//
//func (dbmap *databaseMap) Get(id string) (*models.Order, error) {
//	dbmap.mux.RLock()
//	defer dbmap.mux.RUnlock()
//
//	if _, ok := dbmap.database[id]; !ok {
//		return nil, errors.New("order not found")
//	}
//	return dbmap.database[id], nil
//}
//
//func (dbmap *databaseMap) Create(order *models.Order) {
//	dbmap.mux.Lock()
//	defer dbmap.mux.Unlock()
//	dbmap.counter++
//	order.Id = fmt.Sprintf("order-%d", dbmap.counter)
//	dbmap.database[order.Id] = order
//	log.Print("Create Order ", order)
//}
//
//func (dbmap *databaseMap) Delete(id string) error {
//	dbmap.mux.Lock()
//	defer dbmap.mux.Unlock()
//
//	if _, ok := dbmap.database[id]; !ok {
//		return errors.New("order not found for delete")
//	}
//	delete(dbmap.database, id)
//
//	return nil
//}
//
//func (dbmap *databaseMap) Update(order *models.Order) error {
//	dbmap.mux.Lock()
//	defer dbmap.mux.Unlock()
//	if _, ok := dbmap.database[order.Id]; ok {
//		dbmap.database[order.Id] = order
//		return nil
//	} else {
//		return errors.New("order not found for update")
//	}
//}
//
//func (dbmap *databaseMap) List() ([]*models.Order, error) {
//	dbmap.mux.RLock()
//	defer dbmap.mux.RUnlock()
//	orders := make([]*models.Order, 0, len(dbmap.database))
//	for _, order := range dbmap.database {
//		orders = append(orders, order)
//	}
//	if orders == nil {
//		return nil, errors.New("no orders found for list")
//	}
//	return orders, nil
//}

package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	_, err := s.db.Exec(
		"INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)",
		p.Client, p.Status, p.Address, p.CreatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("ошибка вставки: %w", err)
	}

	var id int
	err = s.db.QueryRow("SELECT last_insert_rowid()").Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("ошибка получения ID: %w", err)
	}

	if id == 0 {
		return 0, fmt.Errorf("неожиданный нулевой ID")
	}

	return id, nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	row := s.db.QueryRow(
		"SELECT number, client, status, address, created_at FROM parcel WHERE number = ?",
		number,
	)
	p := Parcel{}

	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return p, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query(
		"SELECT number, client, status, address, created_at FROM parcel WHERE client = ?",
		client,
	)
	if err != nil {
		return nil, fmt.Errorf("Error executing database query %w", err)
	}

	defer rows.Close()

	var parcels []Parcel

	for rows.Next() {
		var p Parcel
		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("Error reading line %w", err)
		}
		parcels = append(parcels, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Error during iteration over the results: %w", err)
	}
	return parcels, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	result, err := s.db.Exec(
		"UPDATE parcel SET status = ? WHERE number = ?",
		status, number,
	)

	if err != nil {
		return fmt.Errorf("не удалось обновить статус посылки №%d: %w", number, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка проверки количества обновленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("посылка с номером №%d не найдена, статус не обновлен", number)
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	_, err := s.db.Exec("UPDATE parcel SET address = ? WHERE number = ?", address, number)
	return err
}

func (s ParcelStore) Delete(number int) error {
	_, err := s.db.Exec("DELETE FROM parcel WHERE number = ?", number)
	return err
}
func (s ParcelStore) Init() error {
	query := `
        CREATE TABLE IF NOT EXISTS parcel (
            number INTEGER PRIMARY KEY AUTOINCREMENT,
            client INTEGER NOT NULL,
            status TEXT NOT NULL DEFAULT 'registered',
            address TEXT NOT NULL,
            created_at TEXT NOT NULL
        )
    `
	_, err := s.db.Exec(query)
	return err
}

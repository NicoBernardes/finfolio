package investment

import "database/sql"

type Repository interface {
	Create(i *Investment) error
	GetByID(id int) (*Investment, error)
	GetAll() ([]*Investment, error)
	//Update(i *Investment) error
	Delete(id int) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(i *Investment) error {
	query := `
		INSERT INTO investments (
			application_date, value, redemption_date, bank, title, gross_return, tax
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.Exec(
		query,
		i.ApplicationDate,
		i.Value,
		i.RedemptionDate,
		i.Bank,
		i.Title,
		i.GrossReturn,
		i.Tax,
	)

	return err
}

func (r *repository) GetByID(id int) (*Investment, error) {
	query := `
		SELECT id, application_date, value, redemption_date, bank, title, gross_return, tax
		FROM investments
		WHERE id = ?
	`
	qRow := r.db.QueryRow(query, id)

	var i Investment
	err := qRow.Scan(
		&i.ID,
		&i.ApplicationDate,
		&i.Value,
		&i.RedemptionDate,
		&i.Bank,
		&i.Title,
		&i.GrossReturn,
		&i.Tax,
	)

	return &i, err
}

func (r *repository) GetAll() ([]*Investment, error) {
	query := `
		SELECT id, application_date, value, redemption_date, bank, title, gross_return, tax
		FROM investments
	`
	rows, _ := r.db.Query(query)
	defer rows.Close()

	var i []*Investment
	for rows.Next() {
		var inv Investment
		err := rows.Scan(
			&inv.ID,
			&inv.ApplicationDate,
			&inv.Value,
			&inv.RedemptionDate,
			&inv.Bank,
			&inv.Title,
			&inv.GrossReturn,
			&inv.Tax,
		)
		if err != nil {
			return nil, err
		}

		i = append(i, &inv)
	}

	return i, nil
}

func (r *repository) Delete(id int) error {
	query := `DELETE FROM investments WHERE id = ?`

	_, err := r.db.Exec(query, id)
	return err
}

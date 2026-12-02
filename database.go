package main

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

type MyDb struct {
	name string
	db   *sql.DB
}

func (d *MyDb) Init(name string) error {
	d.name = name

	db, err := sql.Open("sqlite", name)
	if err != nil {
		return err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return err
	}
	_, err = db.Exec(Q_createDatabase)
	if err != nil {
		return err
	}

	d.db = db
	return nil
}

func (d *MyDb) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

func QueryTable(db *sql.DB, table string) ([][]string, error) {
	rows, err := db.Query("SELECT * FROM " + table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var result [][]string

	for rows.Next() {
		values := make([]sql.NullString, len(columns))
		dest := make([]interface{}, len(columns))

		for i := range values {
			dest[i] = &values[i]
		}

		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}

		row := make([]string, len(columns))

		for i, v := range values {
			if v.Valid {
				row[i] = v.String
			}
		}

		result = append(result, row)
	}

	return result, rows.Err()
}

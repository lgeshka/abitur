package storage

import (
	"database/sql"
)

type Vuz struct {
	ID        int
	ShortName string
	FullName  string
	URL       string
}

func GetAllVuzs(db *sql.DB, search string) ([]Vuz, error) {
	query := `
		SELECT id, "Короткое_название", "Полное_название", url 
		FROM vuzs 
		WHERE 1=1
	`
	var args []interface{}

	if search != "" {
		query += ` AND (
			"Короткое_название" ILIKE $1 OR 
			"Полное_название" ILIKE $1 OR
			"Короткое_название" % $2 OR 
			"Полное_название" % $2
		) `

		args = append(args, "%"+search+"%", search)
	}

	query += ` ORDER BY id ASC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Vuz
	for rows.Next() {
		var v Vuz
		var shortName, fullName, url sql.NullString

		err := rows.Scan(&v.ID, &shortName, &fullName, &url)
		if err != nil {
			return nil, err
		}

		v.ShortName = shortName.String
		v.FullName = fullName.String
		v.URL = url.String

		list = append(list, v)
	}
	return list, rows.Err()
}

func GetVuzByID(db *sql.DB, id int) (Vuz, error) {
	var v Vuz
	var shortName, fullName, url sql.NullString

	query := `SELECT id, "Короткое_название", "Полное_название", url FROM vuzs WHERE id = $1`
	err := db.QueryRow(query, id).Scan(&v.ID, &shortName, &fullName, &url)
	if err != nil {
		return v, err
	}

	v.ShortName = shortName.String
	v.FullName = fullName.String
	v.URL = url.String
	return v, nil
}

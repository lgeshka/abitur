package storage

import (
	"database/sql"
)

type FieldOfStudy struct {
	Code      string
	Name      string
	LevelName string
}

type Group struct {
	ID   int
	Name string
}

func GetAllSpecialities(db *sql.DB) ([]FieldOfStudy, error) {
	query := `
		SELECT f."Код", f."Название", el.name 
		FROM field_of_study f
		JOIN education_levels el ON f.level_id = el.id
		ORDER BY f.id ASC
	`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []FieldOfStudy
	for rows.Next() {
		var item FieldOfStudy
		err := rows.Scan(&item.Code, &item.Name, &item.LevelName)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func GetAllGroups(db *sql.DB) ([]Group, error) {
	rows, err := db.Query("SELECT id, name FROM field_of_study_groups ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Group
	for rows.Next() {
		var g Group
		err := rows.Scan(&g.ID, &g.Name)
		if err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, rows.Err()
}

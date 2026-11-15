package storage

import (
	"database/sql"
	"fmt"
	"strings"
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

type Level struct {
	ID   int
	Name string
}

func GetAllSpecialities(db *sql.DB, search, groupID, levelID string) ([]FieldOfStudy, error) {
	query := `
		SELECT f."Код", f."Название", el.name 
		FROM field_of_study f
		JOIN education_levels el ON f.level_id = el.id
		WHERE 1=1
	`
	var args []interface{}
	argCount := 1

	if search != "" {
		// Экранируем %, чтобы не сломать SQL
		safeSearch := strings.ReplaceAll(search, "%", "\\%")
		safeSearch = strings.ReplaceAll(safeSearch, "_", "\\_")

		// $1 - для ILIKE (%search%), $2 - для триграмм (search)
		query += fmt.Sprintf(`
			AND (
				f."Код" ILIKE $%d OR 
				f."Название" ILIKE $%d OR
				f."Код" %% $%d OR 
				f."Название" %% $%d
			) `, argCount, argCount, argCount+1, argCount+1)

		args = append(args, "%"+safeSearch+"%", safeSearch)
		argCount += 2
	}

	if groupID != "" {
		query += fmt.Sprintf(` AND f.group_id = $%d `, argCount)
		args = append(args, groupID)
		argCount++
	}

	if levelID != "" {
		query += fmt.Sprintf(` AND f.level_id = $%d `, argCount)
		args = append(args, levelID)
		argCount++
	}

	query += ` ORDER BY f.id ASC`

	rows, err := db.Query(query, args...)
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

func GetAllLevels(db *sql.DB) ([]Level, error) {
	rows, err := db.Query("SELECT id, name FROM education_levels ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Level
	for rows.Next() {
		var l Level
		err := rows.Scan(&l.ID, &l.Name)
		if err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

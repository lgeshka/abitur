package storage

import "database/sql"

type Coordinate struct {
	Latitude  float64        `json:"Latitude"`
	Longitude float64        `json:"Longitude"`
	Address   sql.NullString `json:"Address"`
}

func GetAllCoordinates(db *sql.DB) ([]Coordinate, error) {
	rows, err := db.Query("SELECT latitude, longitude, address FROM coordinates ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Coordinate
	for rows.Next() {
		var c Coordinate
		err := rows.Scan(&c.Latitude, &c.Longitude, &c.Address)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

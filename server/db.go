package main


import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

func GetFavorites(db *sql.DB) (map[string][]byte, error) {
	resp, err := db.Query("select * from favorites")
	if err != nil {
		return nil, err
	}
	defer resp.Close()

	ret := make(map[string][]byte)
	for resp.Next() {
		var name string
		var payload []byte

		err := resp.Scan(&name, &payload)
		if err != nil {
			return nil, err
		}
		ret[name] = payload
	}

	return ret, nil
}

func PutFavorite(db *sql.DB, name string, data []byte) error {
	_, err := db.Exec(
		"insert into favorites (name, pattern) values (?, ?)", name, data,
	)
	return err
}

func DelFavorite(db *sql.DB, name string) error {
	_, err := db.Exec(
		"delete from favorites where name=?", name,
	)
	return err
}

package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
)

var Presets map[string][]byte = map[string][]byte{
	"✿": []byte(`{"type":"SOLID","data":{"color":[88,101,147]}}`),
	"Mintel": []byte(`{"type":"SOLID","data":{"color":[254,219,0]}}`),
	"BB <GO>": []byte(`{"type":"SOLID","data":{"color":[255,160,40]}}`),
	"💅": []byte(`{"type":"SEQUENCE","data":{"colors":[[255,0,0],[252,186,3],[207,207,0],[0,255,0],[0,0,255],[85,0,171],[187,0,250]]}}`),
	"White": []byte(`{"type":"SOLID","data":{"color":[244,187,113]}}`),
	"🍁": []byte(`{"type":"SEQUENCE","data":{"colors":[[218,97,21],[218,178,52],[222,1,84],[129,83,24]]}}`),
	"🎄": []byte(`{"type":"SEQUENCE","data":{"colors":[[211,2,6],[39,161,0]]}}`),
	"🕎": []byte(`{"type":"SEQUENCE","data":{"colors":[[218,178,52],[4,8,176],[190,190,190]]}}`),
}

type FavServer struct {
	DB *sql.DB
}

func (this *FavServer) FavoriteHandler(rw http.ResponseWriter, req *http.Request) {
	switch req.Method {
		case http.MethodGet:
			favs, err := GetFavorites(this.DB)
			if err != nil {
				fmt.Println(err)
				rw.WriteHeader(http.StatusInternalServerError)
				return
			}
			envelope := make(map[string]json.RawMessage)
			for k, v := range favs {
				envelope[k] = v
			}
			rw.Header().Add("Content-Type", "application/json")
			json.NewEncoder(rw).Encode(envelope)
		case http.MethodPost:
			var envelope struct {
				Name string `json:"name"`
				Pattern json.RawMessage `json:"pattern"`
			}
			err := json.NewDecoder(req.Body).Decode(&envelope)
			if err != nil {
				fmt.Printf("error: %e\n", err)
				rw.WriteHeader(http.StatusInternalServerError)
				return
			}
			err = PutFavorite(this.DB, envelope.Name, []byte(envelope.Pattern))
			if err != nil {
				fmt.Printf("error: %e\n", err)
				rw.WriteHeader(http.StatusInternalServerError)
				return
			}
		default:
			rw.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func AllowMethods(h http.Handler, method ...string) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		found := false
		for _, m := range method {
			if req.Method == m {
				found = true
				break
			}
		}
		if !found {
			rw.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		h.ServeHTTP(rw, req)
	})
}

func tryinitialize(db *sql.DB) error {
	var n int

	row := db.QueryRow("select count(*) from sqlite_master where type='table' and name='favorites'")
	err := row.Scan(&n)
	if err != nil {
		return err
	}
	if n == 1 {
		fmt.Println("Data already exists.")
		return nil
	}
	fmt.Println("haven't found the table favorites")
	_, err = db.Exec("create table favorites (name string, pattern blob)")
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare("insert into favorites (name, pattern) values (?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for k, v := range Presets {
		fmt.Printf("Write %s, %s\n", k, v)
		_, err := stmt.Exec(k, v)
		if err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func main() {
	numPixels := flag.Int("n", 30, "number of leds in the strip")
	listenHost := flag.String("host", "127.0.0.1", "host ip to listen on")
	listenPort := flag.Int("port", 4000, "port to listen on")
	crossfadeMs := flag.Int("xfade", 300, "crossfade time between patterns in milliseconds")
	order := flag.String("order", "grb", "color order for leds [rgb, grb]")
	brightness := flag.Float64("brightness", 0.7, "max brightness of the LEDS")

	flag.Parse()

	sh, err := NewStatusHandler(
		*numPixels,
		*order,
		float32(*brightness),
		*crossfadeMs,
	)
	if err != nil {
		panic(err)
	}
	sh.InitializeServer(nil)
	var favs FavServer
	conn, err := sql.Open("sqlite3", "favs.db")
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	if err := tryinitialize(conn); err != nil {
		panic(err);
	}
	favs.DB = conn
	http.HandleFunc("/favorites", favs.FavoriteHandler)
	http.ListenAndServe(fmt.Sprintf("%s:%d", *listenHost, *listenPort), nil)
}

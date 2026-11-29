package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Restaurant struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Address string `json:"address"`
	Rating float32 `json:"rating"`
	Open bool `json:"open"`
}

type API struct { db *sql.DB }

func (a *API) create(w http.ResponseWriter, r *http.Request) {
	var v Restaurant
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil { http.Error(w, err.Error(), 400); return }
	if v.ID == "" || v.Name == "" || v.Address == "" || v.Rating < 0 || v.Rating > 5 {
		http.Error(w, "invalid restaurant", 400); return
	}
	_, err := a.db.ExecContext(r.Context(),
		"INSERT INTO restaurants(id,name,address,rating,is_open) VALUES($1,$2,$3,$4,$5)",
		v.ID,v.Name,v.Address,v.Rating,v.Open)
	if err != nil { http.Error(w, err.Error(), 409); return }
	writeJSON(w, map[string]string{"id":v.ID})
}

func (a *API) byID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/restaurants/")
	if id == "" { http.Error(w, "id required", 400); return }
	if r.Method == http.MethodPatch {
		var body struct { Rating float32 `json:"rating"` }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil { http.Error(w, err.Error(), 400); return }
		if body.Rating < 0 || body.Rating > 5 { http.Error(w, "rating must be 0..5", 400); return }
		res, err := a.db.ExecContext(r.Context(), "UPDATE restaurants SET rating=$1 WHERE id=$2", body.Rating,id)
		if err != nil { http.Error(w, err.Error(), 500); return }
		n,_ := res.RowsAffected(); if n == 0 { http.NotFound(w,r); return }
		writeJSON(w, map[string]bool{"updated":true}); return
	}
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	var v Restaurant
	err := a.db.QueryRowContext(r.Context(),
		"SELECT id,name,address,rating,is_open FROM restaurants WHERE id=$1", id).
		Scan(&v.ID,&v.Name,&v.Address,&v.Rating,&v.Open)
	if errors.Is(err,sql.ErrNoRows) { http.NotFound(w,r); return }
	if err != nil { http.Error(w,err.Error(),500); return }
	writeJSON(w,v)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type","application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	dsn := "host="+env("DB_HOST","db")+" port="+env("DB_PORT","5432")+" user="+env("DB_USER","postgres")+" password="+env("DB_PASSWORD","postgres")+" dbname="+env("DB_NAME","restaurants")+" sslmode=disable"
	db, err := sql.Open("pgx",dsn); if err != nil { log.Fatal(err) }
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(5*time.Minute)
	ctx,cancel := context.WithTimeout(context.Background(),30*time.Second); defer cancel()
	for {
		if err = db.PingContext(ctx); err == nil { break }
		if ctx.Err() != nil { log.Fatalf("cannot connect to db: %v",err) }
		time.Sleep(time.Second)
	}
	_,err = db.ExecContext(ctx,`CREATE TABLE IF NOT EXISTS restaurants (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, address TEXT NOT NULL,
		rating REAL NOT NULL CHECK (rating >= 0 AND rating <= 5), is_open BOOLEAN NOT NULL
	)`)
	if err != nil { log.Fatal(err) }

	api := &API{db:db}
	mux := http.NewServeMux()
	mux.HandleFunc("/health",func(w http.ResponseWriter,r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil { http.Error(w,"database unavailable",503); return }
		w.WriteHeader(200); _,_ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/restaurants",func(w http.ResponseWriter,r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w,"method not allowed",405); return }
		api.create(w,r)
	})
	mux.HandleFunc("/restaurants/",api.byID)
	port := env("APP_PORT","8080")
	srv := &http.Server{Addr:":"+port,Handler:logging(mux),ReadHeaderTimeout:5*time.Second}
	go func(){ log.Printf("restaurant service listening on :%s",port); if e:=srv.ListenAndServe(); e!=nil && e!=http.ErrServerClosed { log.Fatal(e) } }()
	stop:=make(chan os.Signal,1); signal.Notify(stop,syscall.SIGINT,syscall.SIGTERM); <-stop
	shutdown,cancelShutdown:=context.WithTimeout(context.Background(),10*time.Second); defer cancelShutdown()
	_ = srv.Shutdown(shutdown)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		start:=time.Now(); next.ServeHTTP(w,r)
		log.Printf("method=%s path=%s duration=%s",r.Method,r.URL.Path,time.Since(start))
	})
}
func env(k, fallback string) string { if v:=os.Getenv(k); v!="" { return v }; return fallback }
var _ = strconv.IntSize

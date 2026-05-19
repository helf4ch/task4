package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestDbConn(t *testing.T) {
	conn, err := pgx.Connect(context.Background(), dburl)
	if err != nil {
		t.Fatal("no connection to db")
	}

	defer conn.Close(context.Background())

	var greeting string
	err = conn.QueryRow(context.Background(), "select 'Hello, world!'").Scan(&greeting)

	if err != nil {
		t.Fatal("error in QueryRow")
	}
}

func TestApplyMigrations(t *testing.T) {
	applyMigrations()
	db, err := sql.Open("pgx", dburl)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var count int
	err = db.QueryRow("select count(*) from users").Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatal("QueryRow count after migrations didnt return 4 rows")
	}
}

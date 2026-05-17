package main

import (
	"context"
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

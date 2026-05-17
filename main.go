package main

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/pressly/goose/v3"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var dburl = "postgres://postgres:example@localhost:5432"

//go:embed migrations/*.sql
var embedMigrations embed.FS

func applyMigrations() {
	log.Println("apply migrations")

	db, err := sql.Open("pgx", dburl)
	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}

	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatal(err)
	}
}

func selectWhereWithStdDb() {
	log.Println("select and select ... where with database/sql")

	db, err := sql.Open("pgx", dburl)
	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("connection is up")

	ctx := context.Background()

	query1 := "select * from users"
	rows1, err := db.QueryContext(ctx, query1)
	if err != nil {
		log.Fatal(err)
	}
	defer rows1.Close()

	log.Println("query:", query1)
	log.Println("id : name : email")

	for rows1.Next() {
		var (
			id    int
			name  string
			email string
		)

		if err := rows1.Scan(&id, &name, &email); err != nil {
			log.Fatal(err)
		}

		log.Println(id, name, email)
	}

	query2 := "select * from users where id > (select max(id)-2 from users)"
	rows2, err := db.QueryContext(ctx, query2)
	if err != nil {
		log.Fatal(err)
	}
	defer rows2.Close()

	log.Println("query:", query2)
	log.Println("id : name : email")

	for rows2.Next() {
		var (
			id    int
			name  string
			email string
		)

		if err := rows2.Scan(&id, &name, &email); err != nil {
			log.Fatal(err)
		}

		log.Println(id, name, email)
	}
}

type User struct {
	ID    uint
	Name  string
	Email string
}

func crudWithGorm() {
	log.Println("create, update, read, delete with gorm")

	db, err := gorm.Open(postgres.Open(dburl), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	user := User{
		Name:  "Gorm",
		Email: "Gorm@example.com",
	}

	result := gorm.WithResult()
	if err := gorm.G[User](db, result).Create(ctx, &user); err != nil {
		log.Fatal(err)
	}

	log.Println("create user")
	log.Println(user)

	if _, err := gorm.G[User](db).Where("id = ?", user.ID).Update(ctx, "name", "Postgres"); err != nil {
		log.Fatal(err)
	}

	user, err = gorm.G[User](db).Where("id = ?", user.ID).First(ctx)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("update and read user")
	log.Println(user)

	if _, err := gorm.G[User](db).Where("id = ?", user.ID).Delete(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("delete user")
}

func worker(db *pgxpool.Pool, ctx context.Context, i int) {
	tx, _ := db.Begin(ctx)

	tx.Exec(
		ctx,
		"insert into users (name, email) values ($1, $2)",
		fmt.Sprintf("%d", i),
		fmt.Sprintf("%d@example.com", i),
	)

	tx.Commit(ctx)
}

func transactionWithPool() {
	log.Println("transactions with pool")

	ctx := context.Background()

	db, err := pgxpool.New(ctx, dburl)
	if err != nil {
		log.Fatal(err)
	}

	var wg sync.WaitGroup

	log.Println("transactions begin")

	for i := 0; i < 10; i++ {
		wg.Go(func() {
			worker(db, ctx, i+1)
		})
	}

	wg.Wait()

	log.Println("transactions complete")

	query := "select * from users"
	rows, err := db.Query(ctx, query)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	log.Println("should be 10 new rows")
	log.Println("id : name : email")

	for rows.Next() {
		var (
			id    int
			name  string
			email string
		)

		if err := rows.Scan(&id, &name, &email); err != nil {
			log.Fatal(err)
		}

		log.Println(id, name, email)
	}
}

func main() {
	applyMigrations()
	selectWhereWithStdDb()
	crudWithGorm()
	transactionWithPool()
}

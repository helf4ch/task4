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

func applyMigrations() error {
	log.Println("apply migrations")

	db, err := sql.Open("pgx", dburl)
	if err != nil {
		return err
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		return err
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	if err := goose.Up(db, "migrations"); err != nil {
		return err
	}

	return nil
}

func selectWhereWithStdDb() error {
	log.Println("select and select ... where with database/sql")

	db, err := sql.Open("pgx", dburl)
	if err != nil {
		return err
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		return err
	}

	log.Println("connection is up")

	ctx := context.Background()

	query1 := "select id, name, email from users"
	rows1, err := db.QueryContext(ctx, query1)
	if err != nil {
		return err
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
			return err
		}

		log.Println(id, name, email)
	}

	query2 := "select id, name, email from users where id > (select max(id)-$1 from users)"
	paramMaxRows := 3
	rows2, err := db.QueryContext(ctx, query2, paramMaxRows)
	if err != nil {
		return err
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
			return err
		}

		log.Println(id, name, email)
	}

	return nil
}

type User struct {
	ID    uint
	Name  string
	Email string
}

func crudWithGorm() error {
	log.Println("create, update, read, delete with gorm")

	db, err := gorm.Open(postgres.Open(dburl), &gorm.Config{})
	if err != nil {
		return err
	}

	sqlDb, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDb.Close()

	ctx := context.Background()

	user := User{
		Name:  "Gorm",
		Email: "Gorm@example.com",
	}

	if err := gorm.G[User](db).Create(ctx, &user); err != nil {
		return err
	}

	log.Println("create user")
	log.Println(user)

	if _, err := gorm.G[User](db).Where("id = ?", user.ID).Update(ctx, "name", "Postgres"); err != nil {
		return err
	}

	user, err = gorm.G[User](db).Where("id = ?", user.ID).First(ctx)
	if err != nil {
		return err
	}

	log.Println("update and read user")
	log.Println(user)

	if _, err := gorm.G[User](db).Where("id = ?", user.ID).Delete(ctx); err != nil {
		return err
	}

	log.Println("delete user")

	return err
}

func worker(db *pgxpool.Pool, ctx context.Context, errch chan<- error, i int) {
	tx, err := db.Begin(ctx)
	if err != nil {
		errch <- err
		return
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(
		ctx,
		"insert into users (name, email) values ($1, $2) returning id",
		fmt.Sprintf("%d", i),
		fmt.Sprintf("%d@example.com", i),
	)

	var id int
	if err := row.Scan(&id); err != nil {
		errch <- err
		return
	}

	_, err = tx.Exec(
		ctx,
		"insert into users_meta (user_id, meta) values ($1, $2)",
		fmt.Sprintf("%d", id),
		fmt.Sprintf("meta %d", i),
	)
	if err != nil {
		errch <- err
		return
	}

	if err := tx.Commit(ctx); err != nil {
		errch <- err
		return
	}
}

func transactionWithPool() error {
	log.Println("transactions with pool")

	ctx := context.Background()

	db, err := pgxpool.New(ctx, dburl)
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	errch := make(chan error, 10)

	log.Println("transactions begin")

	for i := 0; i < 10; i++ {
		wg.Go(func() {
			worker(db, ctx, errch, i+1)
		})
	}

	wg.Wait()

	close(errch)

	for err := range errch {
		if err != nil {
			log.Println("err in tx", err)
		}
	}

	log.Println("transactions complete")

	query := "select id, name, email from users"
	rows, err := db.Query(ctx, query)
	if err != nil {
		return err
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
			return err
		}

		log.Println(id, name, email)
	}

	return nil
}

func main() {
	if err := applyMigrations(); err != nil {
		log.Fatal(err)
	}

	if err := selectWhereWithStdDb(); err != nil {
		log.Fatal(err)
	}

	if err := crudWithGorm(); err != nil {
		log.Fatal(err)
	}

	if err := transactionWithPool(); err != nil {
		log.Fatal(err)
	}
}

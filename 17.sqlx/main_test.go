package main

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// Chinook をダウンロードしなくても go test で実行できる例。
func Example() {
	db := sqlx.MustOpen("sqlite", ":memory:")
	defer db.Close()
	db.SetMaxOpenConns(1)

	db.MustExec("CREATE TABLE artists (ArtistId INTEGER PRIMARY KEY, Name TEXT)")
	db.MustExec("INSERT INTO artists (ArtistId, Name) VALUES (1, 'Alice'), (2, 'Bob'), (3, 'Carol')")

	if err := run(context.Background(), db, 2); err != nil {
		panic(err)
	}

	// Output:
	// count=3
	// id=3, name=Carol
	// id=2, name=Bob
}

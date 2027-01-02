package main

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

// db タグで検索結果の列名と構造体のフィールドを対応付ける。
type Artist struct {
	ID   int    `db:"ArtistId"`
	Name string `db:"Name"`
}

func main() {
	ctx := context.Background()
	db, err := sqlx.ConnectContext(ctx, "sqlite", "file:chinook.db?mode=ro")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err := run(ctx, db, 5); err != nil {
		panic(err)
	}
}

// 17.sqlx
//
// sqlx は database/sql を拡張したライブラリ。
// 02.Query と 03.QueryRow の例と比較してみる。
func run(ctx context.Context, db *sqlx.DB, limit int) error {
	// 1 行だけ取得する場合は GetContext を使う。
	// 列が 1 つなら、構造体を用意せずに値を直接受け取れる。
	var count int
	if err := db.GetContext(ctx, &count, "SELECT COUNT(*) FROM artists"); err != nil {
		return fmt.Errorf("GetContext: %w", err)
	}
	fmt.Printf("count=%d\n", count)

	// 複数行を取得する場合は SelectContext にスライスのポインタを渡す。
	// 結果をすべてメモリに読み込むため、ここでは LIMIT で件数を絞る。
	var artists []Artist
	const query = "SELECT ArtistId, Name FROM artists ORDER BY ArtistId DESC LIMIT ?"
	if err := db.SelectContext(ctx, &artists, query, limit); err != nil {
		return fmt.Errorf("SelectContext: %w", err)
	}
	for _, artist := range artists {
		fmt.Printf("id=%d, name=%s\n", artist.ID, artist.Name)
	}
	return nil
}

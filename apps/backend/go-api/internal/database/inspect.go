package database

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
)

func InspectDatabase(ctx context.Context, db *bun.DB) error {

	var info struct {
		Database string `bun:"database"`
		Schema   string `bun:"schema"`
		User     string `bun:"username"`
		Address  string `bun:"address"`
		Port     int    `bun:"port"`
	}
	err := db.NewSelect().
		ColumnExpr("current_database() AS database").
		ColumnExpr("current_schema() AS schema").
		ColumnExpr("current_user AS username").
		ColumnExpr("inet_server_addr() AS address").
		ColumnExpr("inet_server_port() AS port").
		Scan(ctx, &info)
	if err != nil {
		return err
	}
	fmt.Println("========== DATABASE INFO ==========")
	fmt.Println("Database :", info.Database)
	fmt.Println("Schema   :", info.Schema)
	fmt.Println("User     :", info.User)
	fmt.Println("Address  :", info.Address)
	fmt.Println("Port     :", info.Port)
	fmt.Println("===================================")
	return nil

}
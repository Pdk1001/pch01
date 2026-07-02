//go:build ignore

package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := flag.String("db", "../data/downtime_tracker.db", "db path")
	flag.Parse()

	db, err := sql.Open("sqlite", *dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT reason_code, category, reason FROM downtime_reasons ORDER BY id")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("reason_code | category | reason")
	fmt.Println("------------|----------|-------")
	nullCount := 0
	for rows.Next() {
		var code sql.NullInt64
		var cat, reason string
		rows.Scan(&code, &cat, &reason)
		if code.Valid {
			fmt.Printf("%-11d | %-30s | %s\n", code.Int64, cat, reason)
		} else {
			nullCount++
			fmt.Printf("NULL        | %-30s | %s\n", cat, reason)
		}
	}
	if nullCount > 0 {
		fmt.Printf("\n⚠️  %d rows have NULL reason_code — HMI acknowledgment lookup will fail!\n", nullCount)
	} else {
		fmt.Println("\n✅ All reason_code values are populated.")
	}
}

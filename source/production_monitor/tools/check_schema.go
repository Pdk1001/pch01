package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "production.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	fmt.Println("🔍 Database Schema:")
	fmt.Println("====================================================")

	// Check table schema
	rows, err := db.Query("SELECT sql FROM sqlite_master WHERE type='table'")
	if err != nil {
		log.Fatal("Failed to get schema:", err)
	}
	defer rows.Close()

	for rows.Next() {
		var sql string
		rows.Scan(&sql)
		fmt.Println(sql)
	}

	fmt.Println("\n🔍 Sample Data:")
	fmt.Println("====================================================")

	// Get any data from current_production
	rows2, err := db.Query("SELECT * FROM current_production LIMIT 3")
	if err != nil {
		log.Fatal("Failed to query current_production:", err)
	}
	defer rows2.Close()

	// Get column names
	columns, _ := rows2.Columns()
	fmt.Println("Columns:", columns)

	// Print first few rows
	for rows2.Next() {
		values := make([]interface{}, len(columns))
		valuePointers := make([]interface{}, len(columns))
		for i := range values {
			valuePointers[i] = &values[i]
		}

		rows2.Scan(valuePointers...)

		fmt.Print("Row: ")
		for i, val := range values {
			if val != nil {
				fmt.Printf("%s=%v ", columns[i], val)
			} else {
				fmt.Printf("%s=NULL ", columns[i])
			}
		}
		fmt.Println()
	}
}

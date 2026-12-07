package main

import (
	"fmt"
	"testing"
)

type DB struct {
	name string
}

func (db *DB) Close() {
	fmt.Println("Database closed:", db.name)
}

func setupDB() *DB {
	fmt.Println("Setting up database")
	return &DB{name: "testdb"}
}

func TestQuestion4(t *testing.T) {
	db := setupDB()
	t.Cleanup(func() { db.Close() })
	// run tests
	fmt.Println("Running test")
}

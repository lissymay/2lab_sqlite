package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type product struct {
	id      int
	model   string
	company string
	price   int
}

func main() {
	// Открытие соединения с базой данных
	db, err := sql.Open("sqlite", "store.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Создание таблицы (если её ещё нет)
	createTableSQL := `CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		model TEXT,
		company TEXT,
		price INTEGER
	);`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		panic(err)
	}

	fmt.Println("Таблица products готова к использованию.")

	// Добавление данных
	fmt.Println("\n--- Добавление данных ---")
	result, err := db.Exec("INSERT INTO products (model, company, price) VALUES (?, ?, ?)",
		"iPhone X", "Apple", 72000)
	if err != nil {
		panic(err)
	}
	lastID, _ := result.LastInsertId()
	rowsAffected, _ := result.RowsAffected()
	fmt.Printf("Добавлен товар с ID: %d, затронуто строк: %d\n", lastID, rowsAffected)

	// Получение всех данных
	fmt.Println("\n--- Получение всех товаров ---")
	rows, err := db.Query("SELECT * FROM products")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var products []product
	for rows.Next() {
		var p product
		err := rows.Scan(&p.id, &p.model, &p.company, &p.price)
		if err != nil {
			fmt.Println(err)
			continue
		}
		products = append(products, p)
	}

	for _, p := range products {
		fmt.Printf("ID: %d, Модель: %s, Компания: %s, Цена: %d\n", p.id, p.model, p.company, p.price)
	}

	// Получение товаров с ценой > 70 000
	fmt.Println("\n--- Товары с ценой > 70 000 ---")
	rows, err = db.Query("SELECT * FROM products WHERE price > ?", 70000)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	for rows.Next() {
		var p product
		err := rows.Scan(&p.id, &p.model, &p.company, &p.price)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("ID: %d, Модель: %s, Компания: %s, Цена: %d\n", p.id, p.model, p.company, p.price)
	}

	// Получение одного товара по ID
	fmt.Println("\n--- Товар с ID = 1 ---")
	row := db.QueryRow("SELECT * FROM products WHERE id = ?", 1)
	var prod product
	err = row.Scan(&prod.id, &prod.model, &prod.company, &prod.price)
	if err != nil {
		panic(err)
	}
	fmt.Printf("ID: %d, Модель: %s, Компания: %s, Цена: %d\n", prod.id, prod.model, prod.company, prod.price)

	// Обновление данных
	fmt.Println("\n--- Обновление данных (цена товара с ID = 1) ---")
	result, err = db.Exec("UPDATE products SET price = ? WHERE id = ?", 69000, 1)
	if err != nil {
		panic(err)
	}
	rowsAffected, _ = result.RowsAffected()
	fmt.Printf("Обновлено строк: %d\n", rowsAffected)

	// Удаление данных
	fmt.Println("\n--- Удаление данных (товар с ID = 1) ---")
	result, err = db.Exec("DELETE FROM products WHERE id = ?", 1)
	if err != nil {
		panic(err)
	}
	rowsAffected, _ = result.RowsAffected()
	fmt.Printf("Удалено строк: %d\n", rowsAffected)
}

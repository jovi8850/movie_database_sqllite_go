package main

import (
	"bufio"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	_ "modernc.org/sqlite" // cgo-free SQLite driver
)

func main() {

	// ------------------------------------------
	// 1. Open or create the SQLite database
	// ------------------------------------------
	db, err := sql.Open("sqlite", "movies.db")
	if err != nil {
		log.Fatal("Could not open SQLite DB:", err)
	}
	defer db.Close()

	// Verify DB connection
	if err := db.Ping(); err != nil {
		log.Fatal("Database connection failed:", err)
	}
	fmt.Println("Connected to SQLite database.")

	// ------------------------------------------
	// 2. Load and execute schema.sql
	// ------------------------------------------
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		log.Fatal("Cannot read schema.sql:", err)
	}

	_, err = db.Exec(string(schema))
	if err != nil {
		log.Fatal("Schema execution failed:", err)
	}
	fmt.Println("Tables created successfully.")

	// ------------------------------------------
	// 3. Load CSV data (all four files)
	// ------------------------------------------
	fmt.Println("Loading CSV data...")

	if err := loadMovies(db); err != nil {
		log.Fatal("Movie import failed:", err)
	}
	if err := loadGenres(db); err != nil {
		log.Fatal("Genre import failed:", err)
	}
	if err := loadActors(db); err != nil {
		log.Fatal("Actor import failed:", err)
	}
	if err := loadRoles(db); err != nil {
		log.Fatal("Role import failed:", err)
	}

	fmt.Println("All CSV files successfully imported.")

	// ------------------------------------------
	// 4. Run an example query
	// ------------------------------------------
	fmt.Println("\nAverage Rank by Genre:")
	query := `
        SELECT g.genre, ROUND(AVG(m.rank),2) AS avg_rank
        FROM movies m
        JOIN genres g ON m.movie_id = g.movie_id
        GROUP BY g.genre
        ORDER BY avg_rank DESC;
    `

	rows, err := db.Query(query)
	if err != nil {
		log.Fatal("Query failed:", err)
	}
	defer rows.Close()

	for rows.Next() {
		var genre string
		var avgRank float64
		if err := rows.Scan(&genre, &avgRank); err != nil {
			log.Println("Scan failed:", err)
			continue
		}
		fmt.Printf("%-20s  %.2f\n", genre, avgRank)
	}
}

/* ============================================================
   Generic CSV Loader Helper
   ============================================================ */

func loadCSV(path string, handler func([]string) error) error {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("failed to open CSV '%s': %w", path, err)
	}
	defer file.Close()

	reader := csv.NewReader(bufio.NewReader(file))

	// Skip header row
	if _, err := reader.Read(); err != nil {
		return fmt.Errorf("failed to read header of '%s': %w", path, err)
	}

	line := 1
	for {
		record, err := reader.Read()
		if errors.Is(err, os.ErrClosed) {
			return err
		}
		if err != nil {
			break // EOF
		}

		line++
		if err := handler(record); err != nil {
			log.Printf("[WARN] Line %d in %s: %v\n", line, path, err)
		}
	}

	return nil
}

/* ============================================================
   Individual CSV Importers (Movies, Genres, Actors, Roles)
   ============================================================ */

func loadMovies(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
        INSERT OR IGNORE INTO movies (movie_id, name, year, rank)
        VALUES (?, ?, ?, ?)
    `)
	if err != nil {
		return err
	}
	defer stmt.Close()

	err = loadCSV("movie_data/aan520_w5a_movies2000After.csv", func(record []string) error {
		movieID, _ := strconv.Atoi(record[0])
		year, _ := strconv.Atoi(record[2])
		rank, _ := strconv.ParseFloat(record[3], 64)

		_, err := stmt.Exec(movieID, record[1], year, rank)
		return err
	})

	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func loadGenres(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
        INSERT INTO genres (movie_id, genre)
        VALUES (?, ?)
    `)
	if err != nil {
		return err
	}
	defer stmt.Close()

	err = loadCSV("movie_data/aan520_w5a_genres2000After.csv", func(record []string) error {
		movieID, _ := strconv.Atoi(record[0])
		_, err := stmt.Exec(movieID, record[1])
		return err
	})

	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func loadActors(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
        INSERT OR IGNORE INTO actors (actor_id, first_name, last_name, gender)
        VALUES (?, ?, ?, ?)
    `)
	if err != nil {
		return err
	}
	defer stmt.Close()

	err = loadCSV("movie_data/aan520_w5a_actors2000After.csv", func(record []string) error {
		actorID, _ := strconv.Atoi(record[0])
		_, err := stmt.Exec(actorID, record[1], record[2], record[3])
		return err
	})

	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func loadRoles(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
        INSERT INTO roles (actor_id, movie_id, role)
        VALUES (?, ?, ?)
    `)
	if err != nil {
		return err
	}
	defer stmt.Close()

	err = loadCSV("movie_data/aan520_w5a_roles2000After.csv", func(record []string) error {
		actorID, _ := strconv.Atoi(record[0])
		movieID, _ := strconv.Atoi(record[1])
		_, err := stmt.Exec(actorID, movieID, record[2])
		return err
	})

	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

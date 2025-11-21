# 📘 Movie Database Project

### *Go + SQLite Data Engineering Pipeline*

**MSDS 431 -- Module 10**

## 📌 Overview

This project builds a complete data ingestion and analysis workflow
using **Go** and **SQLite**.\
The application:

1.  Creates an SQLite database based on a **schema.sql** file\
2.  Reads four movie--related CSV files\
3.  Loads the data into normalized relational tables\
4.  Performs an example query analyzing movie rankings

The system models movies, genres, actors, and roles with referential
integrity and duplicate-safe inserts.

## 📂 Project Structure

    Module 10/
    │
    ├── main.go            # Go application (imports CSVs + runs queries)
    ├── schema.sql         # SQL schema defining all tables
    ├── movies.db          # SQLite database (auto-created)
    │
    └── movie_data/
        ├── aan520_w5a_movies2000After.csv
        ├── aan520_w5a_genres2000After.csv
        ├── aan520_w5a_actors2000After.csv
        └── aan520_w5a_roles2000After.csv

## ⚙️ Technologies Used

  Component                Description
  ------------------------ ------------------------------------------------------
  **Go (Golang)**          Used for ingestion logic and SQL execution
  **SQLite**               Lightweight relational database
  **modernc.org/sqlite**   cgo-free Go SQLite driver
  **CSV files**            Raw input data for movies, actors, genres, and roles

## 📘 Database Schema

### **movies**
| Column    | Type                | Notes                    |
|-----------|---------------------|---------------------------|
| movie_id  | INTEGER PRIMARY KEY | Unique movie identifier   |
| name      | TEXT                | Movie title               |
| year      | INTEGER             | Release year              |
| rank      | REAL                | Movie ranking score       |

### **genres**
| Column   | Type    | Notes                     |
|----------|---------|---------------------------|
| movie_id | INTEGER | FK → movies.movie_id      |
| genre    | TEXT    | Genre label               |

### **actors**
| Column     | Type                | Notes                       |
|------------|---------------------|-----------------------------|
| actor_id   | INTEGER PRIMARY KEY | Unique actor identifier     |
| first_name | TEXT                |                             |
| last_name  | TEXT                |                             |
| gender     | TEXT                | M/F                         |

### **roles**
| Column   | Type    | Notes                        |
|----------|---------|------------------------------|
| actor_id | INTEGER | FK → actors.actor_id        |
| movie_id | INTEGER | FK → movies.movie_id        |
| role     | TEXT    | Character name              |


## ⚙️ Features Implemented

-   Schema execution\
-   CSV ingestion\
-   Analytical JOIN query\
-   Prepared statements\
-   Transaction-safe inserts

## ▶️ How to Run the Project

### 1. Initialize module

    go mod init movieapp
    go get modernc.org/sqlite

### 2. Run application

    go run main.go


## GenAI Tools

ChatGPT was used to obtain clarification on assignment requirements, assist with configuring the Go and SQLite environment, and provide examples of code structure and documentation formatting. All generated content was reviewed and independently verified prior to inclusion.

## 🏁 Future Enhancements

-   REST API endpoints\
-   Search UI\
-   Recommendation engine

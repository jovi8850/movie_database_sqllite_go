-- Movies table
CREATE TABLE IF NOT EXISTS movies (
    movie_id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    year INTEGER NOT NULL,
    rank REAL
);

-- Genres table
CREATE TABLE IF NOT EXISTS genres (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    movie_id INTEGER NOT NULL,
    genre TEXT NOT NULL,
    FOREIGN KEY(movie_id) REFERENCES movies(movie_id)
);

-- Actors table
CREATE TABLE IF NOT EXISTS actors (
    actor_id INTEGER NOT NULL,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    gender TEXT,
    PRIMARY KEY(actor_id)
);

-- Roles table
CREATE TABLE IF NOT EXISTS roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    actor_id INTEGER NOT NULL,
    movie_id INTEGER NOT NULL,
    role TEXT NOT NULL,
    FOREIGN KEY(actor_id) REFERENCES actors(actor_id),
    FOREIGN KEY(movie_id) REFERENCES movies(movie_id)
);

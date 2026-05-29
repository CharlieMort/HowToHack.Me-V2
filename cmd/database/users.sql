DROP TABLE sessions;
DROP TABLE users;
CREATE TABLE users (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_login_attempt TIMESTAMP DEFAULT NOW()
);
INSERT INTO users (username, email, password_hash) VALUES ('admin', 'admin@admin.com', '$2a$10$PWuLjO4.6NR3YXqfu4PHAuxEqNwUzLwWbISGM3Am0JxUOzcX0WXTe');
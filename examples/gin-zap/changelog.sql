--liquibase formatted sql

--changeset user:1
--comment Create users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

--changeset user:2
--comment Insert initial data
INSERT INTO users (username, email) VALUES ('admin', 'admin@example.com');

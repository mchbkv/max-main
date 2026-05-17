-- migrations/001_init.sql

-- Users table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    max_id VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(255),
    language_code VARCHAR(10),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Exhibits table
CREATE TABLE exhibits (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    image_url VARCHAR(1024),
    location VARCHAR(255)
);

-- Index for fast user lookup by messenger ID
CREATE INDEX idx_users_max_id ON users(max_id);

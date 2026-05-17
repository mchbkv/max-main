-- migrations/002_quests.sql

-- Quests table
CREATE TABLE quests (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    reward_points INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Questions table
CREATE TABLE questions (
    id SERIAL PRIMARY KEY,
    quest_id INT NOT NULL REFERENCES quests(id) ON DELETE CASCADE,
    exhibit_id INT REFERENCES exhibits(id) ON DELETE SET NULL,
    text TEXT NOT NULL,
    correct_answer VARCHAR(255) NOT NULL,
    options JSONB NOT NULL, -- Array of answer choices, e.g. ["A", "B", "C", "D"]
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- User quest progress table
CREATE TABLE user_quest_progress (
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    quest_id INT NOT NULL REFERENCES quests(id) ON DELETE CASCADE,
    score INT NOT NULL DEFAULT 0,
    is_completed BOOLEAN NOT NULL DEFAULT FALSE,
    completed_at TIMESTAMP WITH TIME ZONE,
    PRIMARY KEY (user_id, quest_id)
);

-- Indexes
CREATE INDEX idx_questions_quest_id ON questions(quest_id);

CREATE TABLE IF NOT EXISTS comments (
    id SERIAL PRIMARY KEY,
    user_email TEXT NOT NULL,
    model_id INT NOT NULL REFERENCES models(id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT now()
);
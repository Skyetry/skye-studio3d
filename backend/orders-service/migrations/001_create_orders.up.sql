CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    user_email TEXT NOT NULL,
    total_price INT NOT NULL,
    status TEXT NOT NULL DEFAULT 'success',
    created_at TIMESTAMP DEFAULT now()
);
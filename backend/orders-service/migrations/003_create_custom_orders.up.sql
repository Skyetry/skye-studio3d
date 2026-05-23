CREATE TABLE IF NOT EXISTS custom_orders (
    id SERIAL PRIMARY KEY,
    user_email TEXT NOT NULL,
    description TEXT NOT NULL,
    image_url TEXT,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT now()
);
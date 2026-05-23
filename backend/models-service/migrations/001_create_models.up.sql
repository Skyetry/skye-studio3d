CREATE TABLE IF NOT EXISTS models (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    image_url TEXT NOT NULL,
    category TEXT NOT NULL,
    price INT NOT NULL,
    is_discounted BOOLEAN DEFAULT false,
    discount_price INT DEFAULT 0,
    views INT DEFAULT 0,
    comments INT DEFAULT 0,
    stars INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT now()
);
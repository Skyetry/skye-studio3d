CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    model_id INT NOT NULL,
    quantity INT NOT NULL,
    price INT NOT NULL
);
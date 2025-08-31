CREATE TABLE group_cache(
    id INTEGER PRIMARY KEY ,
    name TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE products(
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE group_products(
    group_id INTEGER NOT NULL REFERENCES group_cache(id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products(id) ON DELETE CASCADE,
    is_purchased BOOLEAN DEFAULT FALSE,
    PRIMARY KEY (group_id, product_id)
);
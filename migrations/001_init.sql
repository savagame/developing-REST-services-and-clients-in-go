CREATE TABLE quotes (
    id SERIAL PRIMARY KEY,
    author TEXT NOT NULL,
    quote TEXT NOT NULL
);

INSERT INTO quotes (author, quote) VALUES
('Einstein', 'Life is like riding a bicycle. To keep your balance, you must keep moving.'),
('Einstein', 'Imagination is more important than knowledge.'),
('Nietzsche', 'That which does not kill us makes us stronger.');
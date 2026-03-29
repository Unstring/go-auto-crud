-- Test schema for Go-CRUD-API

CREATE TABLE IF NOT EXISTS categories (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS tags (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS posts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT,
    category_id INT,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (category_id) REFERENCES categories(id)
);

CREATE TABLE IF NOT EXISTS comments (
    id INT AUTO_INCREMENT PRIMARY KEY,
    post_id INT NOT NULL,
    user_id INT NOT NULL,
    message TEXT NOT NULL,
    FOREIGN KEY (post_id) REFERENCES posts(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE IF NOT EXISTS post_tags (
    id INT AUTO_INCREMENT PRIMARY KEY,
    post_id INT NOT NULL,
    tag_id INT NOT NULL,
    FOREIGN KEY (post_id) REFERENCES posts(id),
    FOREIGN KEY (tag_id) REFERENCES tags(id)
);

-- Seed data
INSERT INTO categories (name) VALUES ('Technology'), ('Science'), ('Web development');
INSERT INTO tags (name) VALUES ('Funny'), ('Informational'), ('Tutorial');
INSERT INTO users (username, phone) VALUES ('alice', '555-1234'), ('bob', '555-5678');
INSERT INTO posts (user_id, category_id, title, content) VALUES
    (1, 1, 'Hello world!', 'Welcome to the first post.'),
    (2, 3, 'Black is the new red', 'This is the second post.');
INSERT INTO comments (post_id, user_id, message) VALUES
    (1, 1, 'Hi!'),
    (1, 2, 'Hi again!');
INSERT INTO post_tags (post_id, tag_id) VALUES (2, 1), (2, 2);

-- No PostgreSQL, a criação de banco de dados geralmente é feita fora de scripts de tabelas,
-- mas o comando básico seria:
-- CREATE DATABASE devbook;
-- \c devbook; -- (comando psql para conectar ao banco)

DROP TABLE IF EXISTS folowers CASCADE;
DROP TABLE IF EXISTS followers CASCADE;
DROP TABLE IF EXISTS users CASCADE;

CREATE TABLE users(
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    nick VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(100) NOT NULL,
    createdAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE followers(
    users_id INT NOT NULL,
    FOREIGN KEY (users_id)
    REFERENCES users(id)
    ON DELETE CASCADE,

    seguidor_id INT NOT NULL,
    FOREIGN KEY (seguidor_id)
    REFERENCES users(id)
    ON DELETE CASCADE,

    PRIMARY KEY(users_id, seguidor_id)
);

CREATE TABLE folowers(
    id SERIAL PRIMARY KEY,
    title VARCHAR(50) NOT NULL,
    content VARCHAR(300) NOT NULL,

    author_id INT NOT NULL,
    FOREIGN KEY (author_id)
    REFERENCES users(id)
    ON DELETE CASCADE,

    likes INT DEFAULT 0,
    createdAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

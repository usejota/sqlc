CREATE TYPE mood AS ENUM ('sad', 'happy');
CREATE TABLE pet (id integer PRIMARY KEY, mood mood NOT NULL);

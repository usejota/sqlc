CREATE SCHEMA other;

CREATE TYPE unused_enum AS ENUM ('a', 'b');
CREATE TYPE kept_enum AS ENUM ('c', 'd');
CREATE TYPE other.kept_enum AS ENUM ('e', 'f');
CREATE TYPE other.unused_enum AS ENUM ('g', 'h');
CREATE TYPE kept_table_enum AS ENUM ('i', 'j');
CREATE TYPE kept_table_null_enum AS ENUM ('k', 'l');
CREATE TYPE kept_table_array_enum AS ENUM ('m', 'n');

CREATE TABLE used_table (id integer PRIMARY KEY);
CREATE TABLE unused_table (id integer PRIMARY KEY, value unused_enum NOT NULL);
CREATE TABLE kept_table (
    id     integer PRIMARY KEY,
    value  kept_table_enum NOT NULL,
    other  kept_table_null_enum,
    others kept_table_array_enum[] NOT NULL
);

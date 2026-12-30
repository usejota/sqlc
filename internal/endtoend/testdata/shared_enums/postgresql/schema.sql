CREATE SCHEMA other;

CREATE TYPE mood AS ENUM ('sad', 'happy');
CREATE TYPE size AS ENUM ('small', 'large');
CREATE TYPE other.mood AS ENUM ('calm', 'angry');
CREATE TYPE unqueried AS ENUM ('a', 'b');
CREATE TYPE private AS ENUM ('c', 'd');

CREATE TABLE person (
    id          integer PRIMARY KEY,
    mood        mood NOT NULL,
    last_mood   mood,
    all_moods   mood[] NOT NULL,
    size        size,
    other_mood  other.mood NOT NULL,
    private     private NOT NULL,
    custom_mood mood NOT NULL,
    null_mood   mood,
    ptr_mood    mood NOT NULL,
    gen_mood    mood
);

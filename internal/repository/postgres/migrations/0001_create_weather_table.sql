-- +migrate Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS weathers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    city VARCHAR(120) NOT NULL,
    country VARCHAR(60) NOT NULL,
    temperature DOUBLE PRECISION NOT NULL,
    description VARCHAR(255),
    humidity INTEGER NOT NULL,
    wind_speed DOUBLE PRECISION NOT NULL,
    fetched_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_city_country UNIQUE (city, country)
);

CREATE INDEX idx_city ON weathers(city);
CREATE INDEX idx_created_at ON weathers(created_at DESC);

-- +migrate Down
DROP TABLE IF EXISTS weather;
DROP EXTENSION IF EXISTS "uuid-ossp";
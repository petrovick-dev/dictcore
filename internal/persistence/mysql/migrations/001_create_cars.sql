CREATE TABLE IF NOT EXISTS cars (
    id VARCHAR(37) NOT NULL,
    brand VARCHAR(255) NOT NULL,
    model VARCHAR(255) NOT NULL,
    year SMALLINT NOT NULL,
    color VARCHAR(255) NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT cars_year_range CHECK (year >= 1886 AND year <= 2100)
) ENGINE=InnoDB;

CREATE TABLE tokens
(
    id          SERIAL PRIMARY KEY,
    userID      INTEGER      NOT NULL,
    value       VARCHAR      NOT NULL
        CONSTRAINT unique_token_value UNIQUE,
    sessionUUID varchar(256) NOT NULL
        CONSTRAINT unique_token_sessionUUID UNIQUE,
    issuedAt    TIMESTAMP    NOT NULL,
    expiredAt   TIMESTAMP    NOT NULL,
    FOREIGN KEY (userID) REFERENCES users (id) ON DELETE CASCADE
);
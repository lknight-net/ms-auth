CREATE TABLE users
(
    id                  SERIAL PRIMARY KEY,
    username            VARCHAR(255) NOT NULL
        CONSTRAINT unique_user_username UNIQUE,
    email               VARCHAR(255) NOT NULL
        CONSTRAINT unique_user_email UNIQUE,
    password            VARCHAR(255),
    isEmailConfirmation BOOLEAN               DEFAULT false,
    createdAt           TIMESTAMP,
    role                VARCHAR(255) NOT NULL DEFAULT 'role_user',
    permissionLogin     VARCHAR(255) NOT NULL DEFAULT 'permission_login_expected'
);
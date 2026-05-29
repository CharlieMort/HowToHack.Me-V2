package database

import (
	"context"
	"os"
	"strings"
	"time"

	"example.com/cmd/tools"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var dbpool *pgxpool.Pool

type UserStruct struct {
	ID               int
	Username         string
	Email            string
	PasswordHash     string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	LastLoginAttempt time.Time
}

func DatabaseInit() {
	var err error
	dbpool, err = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	tools.CheckNilError(err, "Failed connecting to database")
}

func CloseDatabase() {
	dbpool.Close()
}

func GetDatabase() *pgxpool.Pool {
	return dbpool
}

func LoginUser(username string, password string) (UserStruct, error) {
	var user UserStruct

	err := dbpool.QueryRow(context.Background(), `
		UPDATE users
		SET last_login_attempt = NOW()
		WHERE username = $1
		RETURNING 
				id,
				username,
				email,
				password_hash,
				created_at,
				updated_at,
				last_login_attempt;
	`, strings.ToLower(username)).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt, &user.LastLoginAttempt)

	if err != nil {
		return UserStruct{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return UserStruct{}, err
	}

	return user, nil
}

func SignUpUser(username string, email string, password string) {
	_, err := dbpool.Exec(context.Background(), `
		INSERT INTO users (username, email, password_hash)
		VALUES ($1, $2, $3);
	`, strings.ToLower(username), strings.ToLower(email), password)

	tools.CheckNilError(err, "Failed to insert user")
}

func UserExistsCheck_Username(username string) bool {
	var b bool
	err := dbpool.QueryRow(context.Background(), "SELECT EXISTS(SELECT id FROM users WHERE username = $1)", strings.ToLower(username)).Scan(&b)
	if err != nil {
		return false
	}
	return b
}

func UserExistsCheck_Email(email string) bool {
	var b bool
	err := dbpool.QueryRow(context.Background(), "SELECT EXISTS(SELECT id FROM users WHERE email = $1)", strings.ToLower(email)).Scan(&b)
	if err != nil {
		return false
	}
	return b
}

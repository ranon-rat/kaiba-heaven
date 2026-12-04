package db

import (
	"database/sql"
	"errors"
	"log"
	"math"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/mattn/go-sqlite3"
	dbFile "github.com/ranon-rat/kaiba-heaven/db"
	passwordResetDB "github.com/ranon-rat/kaiba-heaven/src/db/passwordReset"
	usersDB "github.com/ranon-rat/kaiba-heaven/src/db/users"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/passwordReset"
	"github.com/ranon-rat/kaiba-heaven/src/domain/roles"
	"github.com/ranon-rat/kaiba-heaven/src/domain/users"
)

var (
	uRepoDB       users.RepoDB
	passResetRepo passwordReset.RepoDB
)

func init() {
	// with this i can add extra functions in the driver :)
	sql.Register("sqlite3_with_funcs", &sqlite3.SQLiteDriver{
		ConnectHook: func(conn *sqlite3.SQLiteConn) error {

			return conn.RegisterFunc(
				"isinf",
				func(a float64) bool {
					return math.IsInf(a, 0)
				},
				true,
			)
		},
	})
}

var DB *sqlx.DB

/*
DELETE FROM request_password_resets WHERE CREATED_AT < (datetime('now', '-1 hour'));
*/
func Setup() {

	if err := os.MkdirAll(consts.DirDB, 0o750); err != nil {
		log.Fatal(err)
	}
	dbPath, err := filepath.Abs(path.Join(consts.DirDB, "database.db"))
	if err != nil {
		log.Fatal(err)
	}
	DB = sqlx.MustConnect("sqlite3_with_funcs", (&url.URL{Scheme: "file", Path: dbPath, RawQuery: "_foreign_keys=on"}).String())
	DB.MustExec("PRAGMA foreign_keys = ON;")

	DB.SetMaxOpenConns(MaxOpenConns)
	DB.SetMaxIdleConns(MaxIdlePoolSize)
	DB.SetConnMaxLifetime(MaxConnLife)
	DB.SetConnMaxIdleTime(MaxConnLife)

	content := readAndCleanComments()
	executeSQLStatements(content)
	if err := ApplyMigrations(DB.DB); err != nil {
		log.Fatal("Error applying database migrations: ", err)
	}
	uRepoDB = usersDB.NewUserDB(DB)
	passResetRepo = passwordResetDB.NewPasswordResetRepo(DB)
	createAdminUser()
	deleteOldRequestPasswordResets()
	deleteOldBannedSessions()

}
func readAndCleanComments() string {
	return dbFile.InitSQL
}

func executeSQLStatements(content string) {
	// Let SQLite parse comments and statement boundaries.
	if _, err := DB.Exec(content); err != nil {
		log.Fatal("Error initializing database: ", err)
	}
}
func createAdminUser() {
	desirableRole := roles.RoleSuperAdmin
	superadminUsers, err := uRepoDB.SearchUsers(&users.SearchUser{
		Role: &desirableRole,
	})
	if err != nil {
		panic(err)
	}
	if len(superadminUsers) > 0 {
		return
	}
	// i should now create a user
	id, err := uRepoDB.InsertUser(&users.NewUser{
		RoleID:   roles.RoleSuperAdmin,
		Username: "admin",
		Password: consts.DefaultPassword,
		Name:     "Admin",
	})
	if err != nil {
		// i should check if there is any conflict
		if sqliteErr, ok := errors.AsType[sqlite3.Error](err); ok {
			if sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
				// handle unique constraint error
				log.Println("Admin user already exists")
				return
			}
			log.Fatal("Error creating admin user: ", err)
			return
		}
		log.Fatal("Error creating admin user: ", err)
		return
	}
	log.Println("Admin user created with id: ", id)
}
func deleteOldBannedSessions() {
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		for range ticker.C {
			if err := uRepoDB.DeleteOldSessions(); err != nil {
				log.Println("error deleting old sessions", err.Error())
				continue
			}
			log.Println("Old banned sessions deleted")
		}
	}()

}
func deleteOldRequestPasswordResets() {
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		for range ticker.C {
			if err := passResetRepo.DeleteOldPasswords(); err != nil {
				log.Println("error deleting old password resets", err.Error())
				continue
			}
			log.Println("old passwords deleted")
		}
	}()
}

package db

import (
	"fmt"
	"log"
	"os"
	"sync"

	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	localDB    *gorm.DB
	remoteDB   *gorm.DB
	sqliteDB   *gorm.DB
	onceLocal  sync.Once
	onceRemote sync.Once
	onceSqlite sync.Once
)

// Connect to local DB
func Local() *gorm.DB {
	onceLocal.Do(func() {
		dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			os.Getenv("LOCAL_DB_USER"),
			os.Getenv("LOCAL_DB_PASS"),
			os.Getenv("LOCAL_DB_HOST"),
			os.Getenv("LOCAL_DB_NAME"),
		)

		var err error
		localDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect to local DB: %v", err)
		}
	})
	return localDB
}

// Connect to remote DB
func Remote() *gorm.DB {
	onceRemote.Do(func() {
		dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			os.Getenv("REMOTE_DB_USER"),
			os.Getenv("REMOTE_DB_PASS"),
			os.Getenv("REMOTE_DB_HOST"),
			os.Getenv("REMOTE_DB_NAME"),
		)

		var err error
		remoteDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect to remote DB: %v", err)
		}
	})
	return remoteDB
}

func Sqlite() *gorm.DB {
	onceSqlite.Do(func() {
		var err error
		sqliteDB, err = gorm.Open(sqlite.Open("ashucli.db"), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect to SQLite DB: %v", err)
		}
	})
	return sqliteDB
}

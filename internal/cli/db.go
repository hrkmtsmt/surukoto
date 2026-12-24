package cli

import (
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

// Taking the write lock at BEGIN makes a parallel command wait. A deferred
// transaction that reads first fails with SQLITE_BUSY when it starts to write.
const lockAtBegin = "?_txlock=immediate"

func withDB(env Env, run func(db *gorm.DB) error) error {
	if err := os.MkdirAll(filepath.Dir(env.DBPath), 0o755); err != nil {
		return err
	}

	db, err := gorm.Open(sqlite.Open(env.DBPath+lockAtBegin), &gorm.Config{Logger: logger.Discard})

	if err != nil {
		return err
	}

	sqlDB, err := db.DB()

	if err != nil {
		return err
	}

	defer sqlDB.Close()

	if err := db.Transaction(func(tx *gorm.DB) error { return tx.AutoMigrate(model.All...) }); err != nil {
		return err
	}

	return run(db)
}

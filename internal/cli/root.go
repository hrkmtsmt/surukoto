package cli

import (
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/hrkmtsmt/surukoto/internal/model"
)

type Env struct {
	Version     string
	DBPath      string
	Stdin       io.Reader
	Stdout      io.Writer
	StdinIsTTY  bool
	StdoutIsTTY bool
	NoColor     bool
	Now         func() time.Time
	Editor      func(initial string) (string, error)
	Celebrate   func(w io.Writer)
}

func Run(commandLine []string, env Env) error {
	if err := os.MkdirAll(filepath.Dir(env.DBPath), 0o755); err != nil {
		return err
	}

	db, err := gorm.Open(sqlite.Open(env.DBPath), &gorm.Config{Logger: logger.Discard})

	if err != nil {
		return err
	}

	sqlDB, err := db.DB()

	if err != nil {
		return err
	}

	defer sqlDB.Close()

	if err := db.AutoMigrate(model.All...); err != nil {
		return err
	}

	root := &cobra.Command{
		Use:           "suru",
		Short:         "A simple todo CLI",
		Version:       env.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.CompletionOptions.DisableDefaultCmd = true
	root.SetArgs(commandLine)
	root.SetIn(env.Stdin)
	root.SetOut(env.Stdout)
	root.SetErr(env.Stdout)
	root.AddCommand(
		newAddCmd(env, db), newListCmd(env, db), newPromoteCmd(env, db), newDemoteCmd(db),
		newCompleteCmd(env, db), newEditCmd(env, db), newDeleteCmd(env, db), newConfigCmd(env, db),
	)

	return root.Execute()
}

func newID() string { return ulid.Make().String() }

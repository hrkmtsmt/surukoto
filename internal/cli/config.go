package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/hrkmtsmt/surukoto/internal/config"
	"github.com/hrkmtsmt/surukoto/internal/model"
	"github.com/hrkmtsmt/surukoto/internal/view"
)

func newConfigCmd(env Env) *cobra.Command {
	var unset bool

	cmd := &cobra.Command{
		Use:   "config [--unset] [<key> [<value>]]",
		Short: "Show or change settings",
		Long:  "Show or change settings.\n\nKeys:\n" + view.ConfigKeys(config.Keys),
		RunE: func(_ *cobra.Command, args []string) error {
			switch {
			case unset && len(args) == 1:
				return withDB(env, func(db *gorm.DB) error { return runConfigUnset(db, args[0]) })
			case unset:
				return errors.New("usage: suru config --unset <key>")
			case len(args) == 0:
				return withDB(env, func(db *gorm.DB) error { return runConfigList(env, db) })
			case len(args) == 1:
				return withDB(env, func(db *gorm.DB) error { return runConfigGet(env, db, args[0]) })
			case len(args) == 2:
				return withDB(env, func(db *gorm.DB) error { return runConfigSet(db, args[0], args[1]) })
			}

			return errors.New("usage: suru config [--unset] [<key> [<value>]]")
		},
	}

	cmd.Flags().BoolVar(&unset, "unset", false, "remove the setting")
	cmd.Flags().SetInterspersed(false)
	return cmd
}

func runConfigList(env Env, db *gorm.DB) error {
	settings := make([]view.Setting, len(config.Keys))

	for i, key := range config.Keys {
		setting, err := readSetting(db, key)

		if err != nil {
			return err
		}

		settings[i] = setting
	}

	fmt.Fprint(env.Stdout, view.Settings(settings))
	return nil
}

func runConfigGet(env Env, db *gorm.DB, name string) error {
	key, err := config.Lookup(name)

	if err != nil {
		return err
	}

	setting, err := readSetting(db, key)

	if err != nil {
		return err
	}

	fmt.Fprint(env.Stdout, view.SettingValue(setting))
	return nil
}

func runConfigSet(db *gorm.DB, name, value string) error {
	key, err := config.Lookup(name)

	if err != nil {
		return err
	}

	if err := key.Validate(value); err != nil {
		return err
	}

	entry := model.ConfigEntry{Key: key.Name, Value: value}
	return db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&entry).Error
}

func runConfigUnset(db *gorm.DB, name string) error {
	key, err := config.Lookup(name)

	if err != nil {
		return err
	}

	return db.Delete(&model.ConfigEntry{Key: key.Name}).Error
}

func readSetting(db *gorm.DB, key config.Key) (view.Setting, error) {
	value, err := readConfig(db, key.Name)
	return view.Setting{Name: key.Name, Value: value, Default: key.Default}, err
}

func readConfig(tx *gorm.DB, key string) (*string, error) {
	var entry model.ConfigEntry
	err := tx.Take(&entry, "key = ?", key).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &entry.Value, nil
}

func focusLimit(tx *gorm.DB) (int, error) {
	value, err := readConfig(tx, config.FocusLimit)

	if err != nil {
		return 0, err
	}

	return config.ParseFocusLimit(value)
}

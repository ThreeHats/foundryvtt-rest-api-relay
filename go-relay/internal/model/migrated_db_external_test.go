package model_test

import (
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func init() {
	model.MigrateTestDB = func(dbType, target string) error {
		cfg := &config.Config{DBType: dbType}
		if dbType == "sqlite" {
			cfg.DataDir = target
		} else {
			cfg.DBUrl = target
		}
		db, err := database.New(cfg)
		if err != nil {
			return err
		}
		defer db.Close()
		return db.Migrate()
	}
}

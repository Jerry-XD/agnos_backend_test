package main

import (
	"flag"

	"agnos_backend_test/internal/app"
	"agnos_backend_test/internal/core/config"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load .env into the process environment for local dev convenience. It does
	// NOT override variables already set (so Docker/compose still wins), and a
	// missing file is fine.
	if err := godotenv.Load(); err == nil {
		logrus.Info("loaded .env")
	}

	var (
		environment = flag.String("environment", "local", "working environment")
		configPath  = flag.String("config", "configs", "path to the config directory")
		migrateUp   = flag.Bool("migrate", false, "apply SQL migrations (up) and exit")
		migrateDown = flag.Int("migrate-down", -1, "roll back N migrations (0 = all) and exit")
		seed        = flag.Bool("seed", false, "insert sample test data and exit")
	)
	flag.Parse()

	cfg, err := config.Load(*configPath, *environment)
	if err != nil {
		logrus.Fatalf("load config: %s", err)
	}

	application, err := app.New(cfg)
	if err != nil {
		logrus.Fatalf("init app: %s", err)
	}

	if *migrateUp || *migrateDown >= 0 {
		sqlDB, err := application.DB().DB()
		if err != nil {
			logrus.Fatalf("get sql db: %s", err)
		}

		if *migrateDown >= 0 {
			n, err := app.MigrateDown(sqlDB, *migrateDown)
			if err != nil {
				logrus.Fatalf("migrate down: %s", err)
			}
			logrus.Infof("rolled back %d migration(s)", n)
			return
		}

		n, err := app.Migrate(sqlDB)
		if err != nil {
			logrus.Fatalf("migrate: %s", err)
		}
		logrus.Infof("applied %d migration(s)", n)
		return
	}

	if *seed {
		if err := app.Seed(application.DB()); err != nil {
			logrus.Fatalf("seed: %s", err)
		}
		logrus.Info("seed complete")
		return
	}

	if err := application.Run(); err != nil {
		logrus.Fatalf("run: %s", err)
	}
}

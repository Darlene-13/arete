package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/Darlene-13/arete"
	"github.com/Darlene-13/arete/internal/database"
)

func main() {
	deploy := flag.Bool("deploy", false, "run as part of a deployment build")
	force := flag.Int("force", -2, "record this version without running migrations")
	flag.Parse()
	if err := run(*deploy, *force); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run(deploy bool, force int) error {
	if env := os.Getenv("VERCEL_ENV"); deploy && env != "" && env != "production" && os.Getenv("MIGRATE_PREVIEW") != "true" {
		fmt.Printf("migrate: skipped for the %s environment\n", env)
		return nil
	}
	url, err := database.DirectURL(os.Getenv)
	if err != nil {
		return err
	}
	if force > -2 {
		return database.Force(url, arete.Migrations, force)
	}
	version, applied, err := database.Migrate(context.Background(), url, arete.Migrations)
	if err != nil {
		return err
	}
	if applied {
		fmt.Printf("migrate: database is now at version %d\n", version)
	} else {
		fmt.Printf("migrate: nothing to do, already at version %d\n", version)
	}
	return nil
}

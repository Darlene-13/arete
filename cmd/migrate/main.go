package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/Darlene-13/arete/internal/env"
	"github.com/Darlene-13/arete/internal/migrations"
)

func init() {
	env.Load()
}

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
	if target := env.Get("VERCEL_ENV"); deploy && target != "" && target != "production" && env.Get("MIGRATE_PREVIEW") != "true" {
		fmt.Printf("migrate: skipped for the %s environment\n", target)
		return nil
	}
	url, err := migrations.DirectURL(env.Get)
	if err != nil {
		return err
	}
	if force > -2 {
		return migrations.Force(url, migrations.Files, force)
	}
	version, applied, err := migrations.Migrate(context.Background(), url, migrations.Files)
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

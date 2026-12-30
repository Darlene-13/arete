package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Darlene-13/arete/internal/auth"
	"github.com/Darlene-13/arete/internal/config"
	"github.com/Darlene-13/arete/internal/database"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "admin:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 2 || args[0] != "reset-password" {
		return fmt.Errorf("usage: admin reset-password <email>")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	store, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Pool.Close()
	fmt.Fprint(os.Stderr, "New password: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return err
	}
	if err := auth.New(store, "").ResetPassword(context.Background(), args[1], strings.TrimRight(line, "\r\n")); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Password changed. Every device has been signed out.")
	return nil
}

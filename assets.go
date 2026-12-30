package arete

import "embed"

//go:embed all:public
var Public embed.FS

//go:embed migrations/*.sql
var Migrations embed.FS

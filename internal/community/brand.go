// Package community serves public pages independently from the private simulator.
package community

import "embed"

//go:embed ui/*
var assets embed.FS

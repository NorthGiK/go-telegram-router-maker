// Package routesmaker generates github.com/go-telegram/bot route handlers from
// a YAML configuration.
//
// The package is intentionally small: load a Config, validate it, generate Go
// source files, then write those files into the target bot project. Developer
// business logic remains in normal bot.HandlerFunc-compatible functions.
package routesmaker

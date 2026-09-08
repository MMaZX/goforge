//go:build !windows

package cliutil

// PrepareConsole is a no-op outside Windows, where terminals handle UTF-8 and
// ANSI escape sequences without any per-process setup.
func PrepareConsole() {}

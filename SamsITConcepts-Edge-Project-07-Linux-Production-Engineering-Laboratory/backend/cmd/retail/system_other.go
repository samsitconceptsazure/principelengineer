//go:build !linux

package main

func system() map[string]any {
	return map[string]any{"scope": "Linux-specific metrics unavailable; use Docker Linux container or Linux VM"}
}

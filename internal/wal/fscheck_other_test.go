//go:build !darwin

package wal

import (
	"os"
	"testing"
)

// fullFsync has nothing to check outside darwin (F_FULLFSYNC is a darwin call).
func fullFsync(*testing.T, *os.File) {}

package testutil

import (
	"testing"

	"github.com/localcompose/fastreleaser/internal/git"
)

func NewBareRepo(t *testing.T, path string) string {
	if err := git.Provider.InitBare(path); err != nil {
		t.Fatalf("init bare repo: %v", err)
	}
	return path
}

func CloneRepo(t *testing.T, remote, local string) string {
	if err := git.Provider.Clone(remote, local); err != nil {
		t.Fatalf("clone repo: %v", err)
	}
	return local
}

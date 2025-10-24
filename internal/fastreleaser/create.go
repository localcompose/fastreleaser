package fastreleaser

import "github.com/localcompose/fastreleaser/internal/git"

var provider git.GitProvider

func init() {
	provider = &git.GoGit{}
	provider = &git.ShellGit{}
}

// Init initializes an empty repo for fast release flow.
func RunCreate(path, tag string) error {
	if err := provider.OpenExistingLocalRepo(path); err != nil {
		return err
	}

	// First commit
	if _, err := provider.CommitEmpty(path, "Fast Release: No tags."); err != nil {
		return err
	}
	if err := provider.Push(path, "main"); err != nil {
		return err
	}

	branch := "fastrelease/" + tag
	if err := provider.CreateBranch(path, "main", branch); err != nil {
		return err
	}
	if _, err := provider.CommitEmpty(path, "Fast Release: "+tag); err != nil {
		return err
	}
	return provider.Push(path, branch)
}

package git

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	gg "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	pfconfig "github.com/go-git/go-git/v5/plumbing/format/config"
	"github.com/go-git/go-git/v5/plumbing/object"
)

type GoGit struct{}

// InitBare creates a new bare git repository (used for remote simulation in tests).
func (g *GoGit) InitBare(path string) error {
	repo, err := gg.PlainInit(path, true)
	if err != nil {
		return err
	}

	// Explicitly set HEAD to "main" (future pushes will then update it)
	head := plumbing.NewSymbolicReference("HEAD", plumbing.NewBranchReferenceName("main"))
	if err := repo.Storer.SetReference(head); err != nil {
		return err
	}
	return nil
}

// Clone clones a remote repository to a local path.
func (g *GoGit) Clone(remote, local string) error {
	_, err := gg.PlainClone(local, false, &gg.CloneOptions{
		URL:      remote,
		Progress: os.Stdout,
	})
	return err
}

func (g *GoGit) Config(path, key, value string) error {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return err
	}

	cfg, err := repo.Config()
	if err != nil {
		return err
	}

	switch key {
	case "user.name":
		cfg.User.Name = value
	case "user.email":
		cfg.User.Email = value
	default:
		// Arbitrary keys: split section.key
		parts := strings.SplitN(key, ".", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid key format: %s", key)
		}
		section, name := parts[0], parts[1]

		sec := cfg.Raw.Section(section)
		if sec == nil {
			sec = &pfconfig.Section{
				Name: section,
				Options: []*pfconfig.Option{
					{Key: name, Value: value},
				},
			}
			cfg.Raw.Sections = append(cfg.Raw.Sections, sec)
		}
	}

	return repo.Storer.SetConfig(cfg)
}

func (g *GoGit) CommitEmptyBare(path, msg string) (Commit, error) {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return Commit{}, err
	}

	// Create an empty tree object
	tree := &object.Tree{}
	obj := repo.Storer.NewEncodedObject()
	if err := tree.Encode(obj); err != nil {
		return Commit{}, fmt.Errorf("failed to encode empty tree: %w", err)
	}
	treeHash, err := repo.Storer.SetEncodedObject(obj)
	if err != nil {
		return Commit{}, fmt.Errorf("failed to store empty tree: %w", err)
	}

	// Create commit object
	commit := &object.Commit{
		Author:    *defaultSig(),
		Committer: *defaultSig(),
		Message:   msg,
		TreeHash:  treeHash,
	}

	commitObj := repo.Storer.NewEncodedObject()
	if err := commit.Encode(commitObj); err != nil {
		return Commit{}, fmt.Errorf("failed to encode commit: %w", err)
	}

	commitHash, err := repo.Storer.SetEncodedObject(commitObj)
	if err != nil {
		return Commit{}, fmt.Errorf("failed to store commit: %w", err)
	}

	// Update main branch to point to this commit
	ref := plumbing.NewHashReference(plumbing.NewBranchReferenceName("main"), commitHash)
	if err := repo.Storer.SetReference(ref); err != nil {
		return Commit{}, fmt.Errorf("failed to set main branch: %w", err)
	}

	return Commit{Hash: commitHash.String(), Message: msg}, nil
}

func (g *GoGit) InitNewLocalRepo(path, branch string) error {
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return errors.New("path already exists")
	}

	repo, err := gg.PlainInit(path, false)
	if err != nil {
		return err
	}

	// Optional: create initial empty commit to establish HEAD
	w, err := repo.Worktree()
	if err != nil {
		return err
	}

	f := filepath.Join(path, ".fastreleaser-empty")
	if err := os.WriteFile(f, []byte("initial"), 0644); err != nil {
		return err
	}
	if _, err := w.Add(".fastreleaser-empty"); err != nil {
		return err
	}

	hash, err := w.Commit("Fast Release: No tags.", &gg.CommitOptions{Author: defaultSig()})
	if err != nil {
		return err
	}

	ref := plumbing.NewHashReference(plumbing.NewBranchReferenceName(branch), hash)
	return repo.Storer.SetReference(ref)
}

func (g *GoGit) OpenExistingLocalRepo(path string) error {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return err
	}

	// Optional: could check HEAD exists
	_, err = repo.Head()
	return err
}

// AddRemote adds a named remote to a repo
func (g *GoGit) AddRemote(path, name, url string) error {
	repo, err := g.PlainOpen(path)
	if err != nil {
		return err
	}
	_, err = repo.CreateRemote(&config.RemoteConfig{
		Name: name,
		URLs: []string{url},
	})
	return err
}

func (g *GoGit) Pull(path, branch string) error {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return err
	}

	w, err := repo.Worktree()
	if err != nil {
		return err
	}

	// fetch latest from origin
	if err := repo.Fetch(&gg.FetchOptions{
		RemoteName: "origin",
		RefSpecs: []config.RefSpec{
			config.RefSpec(fmt.Sprintf("+refs/heads/%s:refs/remotes/origin/%s", branch, branch)),
		},
	}); err != nil && err != gg.NoErrAlreadyUpToDate {
		return err
	}

	// reset local branch to match remote
	refName := plumbing.NewRemoteReferenceName("origin", branch)
	ref, err := repo.Reference(refName, true)
	if err != nil {
		return fmt.Errorf("failed to get remote ref: %w", err)
	}

	return w.Reset(&gg.ResetOptions{
		Mode:   gg.HardReset,
		Commit: ref.Hash(),
	})
}

// CommitEmpty creates an empty commit with the given message.
func (g *GoGit) CommitEmpty(path, msg string) (Commit, error) {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return Commit{}, err
	}
	w, err := repo.Worktree()
	if err != nil {
		return Commit{}, err
	}

	// Create an empty file to force a change
	f := filepath.Join(path, ".fastreleaser-empty")
	if err := os.WriteFile(f, []byte(msg), 0644); err != nil {
		return Commit{}, err
	}
	if _, err := w.Add(".fastreleaser-empty"); err != nil {
		return Commit{}, err
	}

	hash, err := w.Commit(msg, &gg.CommitOptions{
		Author: defaultSig(),
	})
	if err != nil {
		return Commit{}, err
	}
	return Commit{Hash: hash.String(), Message: msg}, nil
}

// Push pushes the current branch to origin.
func (g *GoGit) Push(path, branch string) error {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return err
	}
	return repo.Push(&gg.PushOptions{
		RemoteName: "origin",
		RefSpecs: []config.RefSpec{
			config.RefSpec(fmt.Sprintf("refs/heads/%s:refs/heads/%s", branch, branch)),
		},
	})
}

// CreateBranch creates a new branch from source.
func (g *GoGit) CreateBranch(path, from, name string) error {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return err
	}

	ref, err := repo.Reference(plumbing.NewBranchReferenceName(from), true)
	if err != nil {
		return err
	}

	newRef := plumbing.NewHashReference(plumbing.NewBranchReferenceName(name), ref.Hash())
	return repo.Storer.SetReference(newRef)
}

// ListBranches returns all branch names.
func (g *GoGit) ListBranches(path string) ([]string, error) {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return nil, err
	}
	iter, err := repo.Branches()
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var names []string
	err = iter.ForEach(func(ref *plumbing.Reference) error {
		names = append(names, ref.Name().Short())
		return nil
	})
	return names, err
}

// ListCommits lists commits for a given branch (simple, newest first).
func (g *GoGit) ListCommits(path, branch string) ([]Commit, error) {
	repo, err := gg.PlainOpen(path)
	if err != nil {
		return nil, err
	}

	ref, err := repo.Reference(plumbing.NewBranchReferenceName(branch), true)
	if err != nil {
		return nil, err
	}

	iter, err := repo.Log(&gg.LogOptions{From: ref.Hash()})
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var commits []Commit
	_ = iter.ForEach(func(c *object.Commit) error {
		parentHashes := make([]string, len(c.ParentHashes))
		for i, ph := range c.ParentHashes {
			parentHashes[i] = ph.String()
		}

		commits = append(commits, Commit{
			Hash:        c.Hash.String(),
			Message:     c.Message,
			AuthorName:  c.Author.Name,
			AuthorEmail: c.Author.Email,
			ParentHash:  parentHashes, // now a slice
		})
		return nil
	})
	return commits, nil
}

// HasCommits returns true if the repo at path has at least one commit
func (g *GoGit) HasCommits(path string) (bool, error) {
	repo, err := g.PlainOpen(path)
	if err != nil {
		return false, err
	}
	_, err = repo.Head()
	if err == plumbing.ErrReferenceNotFound {
		return false, nil
	}
	return err == nil, err
}

// PlainOpen opens a repo at path
func (g *GoGit) PlainOpen(path string) (*gg.Repository, error) {
	return gg.PlainOpen(path)
}

// defaultSig provides a consistent test author.
func defaultSig() *object.Signature {
	return &object.Signature{
		Name:  "fastreleaser",
		Email: "fastreleaser@example.com",
		When:  time.Now(),
	}
}

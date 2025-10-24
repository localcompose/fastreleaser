package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ShellGit struct{}

func (g *ShellGit) run(path string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = path
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %v failed: %v, output: %s", args, err, string(out))
	}
	return nil
}

func (g *ShellGit) InitBare(path string) error       { return g.run(path, "init", "--bare") }
func (g *ShellGit) Clone(remote, local string) error { return g.run(".", "clone", remote, local) }

func (g *ShellGit) Config(path, key, value string) error { return g.run(path, "config", key, value) }

func (g *ShellGit) InitNewLocalRepo(path, branch string) error {
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return errors.New("path already exists")
	}

	if err := g.run(path, "init", "-b", branch); err != nil {
		return err
	}

	// Initial empty commit
	f := filepath.Join(path, ".fastreleaser-empty")
	if err := os.WriteFile(f, []byte("initial"), 0644); err != nil {
		return err
	}

	if err := g.run(path, "add", ".fastreleaser-empty"); err != nil {
		return err
	}

	return g.run(path, "commit", "--allow-empty", "-m", "Fast Release: No tags.")
}

func (g *ShellGit) OpenExistingLocalRepo(path string) error {
	_, err := exec.Command("git", "-C", path, "rev-parse", "--verify", "HEAD").Output()
	return err
}

func (g *ShellGit) AddRemote(path, name, url string) error {
	return g.run(path, "remote", "add", name, url)
}
func (g *ShellGit) CommitEmpty(path, msg string) (Commit, error) {
	err := g.run(path, "commit", "--allow-empty", "-m", msg)
	return Commit{
		Hash:    "", /* optional: get hash later */
		Message: msg}, err
}
func (g *ShellGit) Push(path, branch string) error {
	if err := g.run(path, "checkout", branch); err != nil {
		return err
	}
	return g.run(path, "push", "-u", "origin", branch+":"+branch)
}
func (g *ShellGit) CreateBranch(path, from, name string) error {
	if err := g.run(path, "checkout", from); err != nil {
		return err
	}
	return g.run(path, "checkout", "-b", name)
}
func (g *ShellGit) ListBranches(path string) ([]string, error) { /* shell parse output */
	return nil, nil
}
func (g *ShellGit) ListCommits(path, branch string) ([]Commit, error) {
	// Use git log with a predictable separator
	// %H = commit hash
	// %P = parent hashes (space-separated)
	// %an = author name
	// %ae = author email
	// %s = subject/message
	cmd := exec.Command(
		"git", "-C", path,
		"log", branch,
		"--pretty=format:%H%x09%P%x09%an%x09%ae%x09%s",
	)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		// If there are no commits, git log exits with code 128
		if strings.Contains(out.String(), "does not have any commits yet") {
			return []Commit{}, nil
		}
		return nil, fmt.Errorf("git log failed: %v\n%s", err, out.String())
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var commits []Commit
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 5)
		if len(parts) < 5 {
			continue // skip malformed lines
		}
		commit := Commit{
			Hash:        parts[0],
			ParentHash:  strings.Fields(parts[1]), // could be multiple parent hashes
			AuthorName:  parts[2],
			AuthorEmail: parts[3],
			Message:     parts[4],
		}
		commits = append(commits, commit)
	}

	return commits, nil
}

func (g *ShellGit) HasCommits(path string) (bool, error) {
	err := g.run(path, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return false, nil
	}
	return true, nil
}

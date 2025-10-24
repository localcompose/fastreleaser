package fastreleaser_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/localcompose/fastreleaser/internal/fastreleaser"
	"github.com/localcompose/fastreleaser/internal/git"
	"github.com/localcompose/fastreleaser/internal/testutil"
)

func TestCreate_EmptyRemoteRepo(t *testing.T) {
	tmp := t.TempDir()
	remotePath := filepath.Join(tmp, "remote.git")
	localPath := filepath.Join(tmp, "local")

	// 1️⃣ Arrange: Initialize bare remote
	testutil.NewBareRepo(t, remotePath)

	// 2️⃣ Arrange: Assert remote is empty using wrapper
	hasCommits, err := git.Provider.HasCommits(remotePath)
	require.NoError(t, err)
	require.False(t, hasCommits, "Arrange: remote should start empty")

	// 3️⃣ Arrange: Init local repo
	require.NoError(t, git.Provider.InitNewLocalRepo(localPath, "main"))

	// 4️⃣ Arrange: Add origin remote
	require.NoError(t, git.Provider.AddRemote(localPath, "origin", remotePath))

	// ✅ Arrange: Configure user identity for commits (needed in CI)
	require.NoError(t, git.Provider.Config(localPath, "user.name", "FastReleaser"))
	require.NoError(t, git.Provider.Config(localPath, "user.email", "fastreleaser@example.com"))

	// 5️⃣ Act: Run fastreleaser create
	require.NoError(t, fastreleaser.RunCreate(localPath, "v"))

	// 6️⃣ Assert: Verify remote state directly (no clone needed)

	// List branches on the bare remote
	branches, err := git.Provider.ListBranches(remotePath)
	require.NoError(t, err)
	expectedBranches := []string{
		"main",
		"fastrelease/v",
	}
	require.ElementsMatch(t, branches, expectedBranches, "remote should contain only the expected branches")

	// List commits on each branch
	commitsMain, err := git.Provider.ListCommits(remotePath, "main")
	require.NoError(t, err)
	require.Len(t, commitsMain, 1)
	require.Contains(t, commitsMain[0].Message, "No tags")

	// Check fastrelease/v branch
	commitsFast, err := git.Provider.ListCommits(remotePath, "fastrelease/v")
	require.NoError(t, err)
	require.Len(t, commitsFast, 2)

	// Head commit (the latest one)
	headCommit := commitsFast[0]
	parentCommit := commitsFast[1]

	// Validate messages
	require.Contains(t, headCommit.Message, "v")
	require.Contains(t, parentCommit.Message, "No tags")

	// Validate ancestry
	require.Len(t, headCommit.ParentHash, 1, "fastrelease/v commit should have exactly one parent")
	require.Equal(t, parentCommit.Hash, headCommit.ParentHash[0], "fastrelease/v commit should directly descend from main commit")
}

func TestCreate_NonEmptyRemoteRepo(t *testing.T) {
	tmp := t.TempDir()
	remotePath := filepath.Join(tmp, "remote.git")
	localPath := filepath.Join(tmp, "local")

	// 1️⃣ Arrange: Initialize bare remote
	testutil.NewBareRepo(t, remotePath)

	git.Provider.CommitEmptyBare(remotePath, "Pre-Fast Release: Arbitrary commit.")

	// 2️⃣ Arrange: Assert remote is empty using wrapper
	hasCommits, err := git.Provider.HasCommits(remotePath)
	require.NoError(t, err)
	require.True(t, hasCommits, "Arrange: remote should start non-empty")

	// 3️⃣ Arrange: Init local repo
	// require.NoError(t, git.Provider.InitNewLocalRepo(localPath, "main"))
	// require.NoError(t, git.Provider.AddRemote(localPath, "origin", remotePath))
	// require.NoError(t, git.Provider.Pull(localPath, "main"))
	require.NoError(t, git.Provider.Clone(remotePath, localPath)) // , "main"

	// ✅ Arrange: Configure user identity for commits (needed in CI)
	require.NoError(t, git.Provider.Config(localPath, "user.name", "FastReleaser"))
	require.NoError(t, git.Provider.Config(localPath, "user.email", "fastreleaser@example.com"))

	// 5️⃣ Act: Run fastreleaser create
	require.NoError(t, fastreleaser.RunCreate(localPath, "v"))

	// 6️⃣ Assert: Verify remote state directly (no clone needed)

	// List branches on the bare remote
	branches, err := git.Provider.ListBranches(remotePath)
	require.NoError(t, err)
	expectedBranches := []string{
		"main",
		"fastrelease/v",
	}
	require.ElementsMatch(t, branches, expectedBranches, "remote should contain only the expected branches")

	// List commits on each branch
	commitsMain, err := git.Provider.ListCommits(remotePath, "main")
	require.NoError(t, err)
	require.Len(t, commitsMain, 2) // TODO1: make it 1 if injection commit already present
	require.Contains(t, commitsMain[0].Message, "No tags", "Wrong HEAD in default branch")
	require.Contains(t, commitsMain[1].Message, "Pre-Fast Release: Arbitrary commit", "Wrong base commit")

	// Check fastrelease/v branch
	commitsFast, err := git.Provider.ListCommits(remotePath, "fastrelease/v")
	require.NoError(t, err)
	require.Len(t, commitsFast, 3)

	// Head commit (the latest one)
	headCommit := commitsFast[0]
	parentCommit := commitsFast[1]
	baseCommit := commitsFast[1]

	// Validate messages
	require.Contains(t, headCommit.Message, "v")
	require.Contains(t, parentCommit.Message, "No tags")

	// Validate ancestry
	require.Len(t, headCommit.ParentHash, 1, "fastrelease/v commit should have exactly one parent")
	require.Equal(t, parentCommit.Hash, headCommit.ParentHash[0], "fastrelease/v commit should directly descend from default HEAD commit")

	// Validate base
	require.Len(t, parentCommit.ParentHash, 1, "fastreleaser inject commit should have exactly one parent")
	require.Equal(t, baseCommit.Hash, headCommit.ParentHash[0], "fastreleaser inject commit should directly descend from base commit")
}

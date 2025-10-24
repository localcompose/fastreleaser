package fastreleaser_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/localcompose/fastreleaser/internal/fastreleaser"
	"github.com/localcompose/fastreleaser/internal/git"
	"github.com/localcompose/fastreleaser/internal/testutil"
)

func TestInit_EmptyRemoteRepo(t *testing.T) {
	tmp := t.TempDir()
	remotePath := filepath.Join(tmp, "remote.git")
	localPath := filepath.Join(tmp, "local")

	// 1️⃣ Arrange: Initialize bare remote
	testutil.NewBareRepo(t, remotePath)

	// 2️⃣ Arrange: Assert remote is empty using wrapper
	hasCommits, err := git.HasCommits(remotePath)
	require.NoError(t, err)
	require.False(t, hasCommits, "remote should start empty")

	// 3️⃣ Arrange: Init local repo
	require.NoError(t, git.InitNewLocalRepo(localPath, "main"))

	// 4️⃣ Arrange: Add origin remote
	require.NoError(t, git.AddRemote(localPath, "origin", remotePath))

	// ✅ Arrange: Configure user identity for commits (needed in CI)
	require.NoError(t, git.Config(localPath, "user.name", "FastReleaser"))
	require.NoError(t, git.Config(localPath, "user.email", "fastreleaser@example.com"))

	// 5️⃣ Act: Run fastreleaser create 
	require.NoError(t, fastreleaser.RunCreate(localPath, "v"))

	// 6️⃣ Assert: Verify remote state directly (no clone needed)

	// List branches on the bare remote
	branches, err := git.ListBranches(remotePath)
	require.NoError(t, err)
	expectedBranches := []string{
		"main",
		"fastrelease/v",
	}
	require.ElementsMatch(t, branches, expectedBranches, "remote should contain only the expected branches")

	// List commits on each branch
	commitsMain, err := git.ListCommits(remotePath, "main")
	require.NoError(t, err)
	require.Len(t, commitsMain, 1)
	require.Contains(t, commitsMain[0].Message, "No tags")

	// Check fastrelease/v branch
	commitsFast, err := git.ListCommits(remotePath, "fastrelease/v")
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

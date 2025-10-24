package git

type GitProvider interface {
	InitBare(path string) error

	CommitEmptyBare(path, msg string) (Commit, error)

	// Initializes a brand-new local repository. Fails if path exists.
	InitNewLocalRepo(path, branch string) error

	// 🆕 Configure repo-local git settings
	Config(path, key, value string) error

	// Opens an existing local repository. Fails if repo does not exist.
	OpenExistingLocalRepo(path string) error

	Clone(remote, local string) error
	AddRemote(path, name, url string) error
	Pull(path, branch string) error
	CommitEmpty(path, msg string) (Commit, error)
	Push(path, branch string) error
	CreateBranch(path, from, name string) error
	ListBranches(path string) ([]string, error)
	ListCommits(path, branch string) ([]Commit, error)
	HasCommits(path string) (bool, error)
}

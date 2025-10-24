package git

type GitProvider interface {
	InitBare(path string) error

	// Initializes a brand-new local repository. Fails if path exists.
	InitNewLocalRepo(path, branch string) error

	// 🆕 Configure repo-local git settings
	Config(path, key, value string) error

	// Opens an existing local repository. Fails if repo does not exist.
	OpenExistingLocalRepo(path string) error

	Clone(remote, local string) error
	AddRemote(path, name, url string) error
	CommitEmpty(path, msg string) (Commit, error)
	Push(path, branch string) error
	CreateBranch(path, from, name string) error
	ListBranches(path string) ([]string, error)
	ListCommits(path, branch string) ([]Commit, error)
	HasCommits(path string) (bool, error)
}

// type GoGit struct{}

// func (g *GoGit) InitBare(path string) error { return InitBare(path) }

// func (g *GoGit) Config(path, key, value string) error { return Config(path, key, value) }
// func (g *GoGit) InitNewLocalRepo(path, branch string) error { return InitNewLocalRepo(path, branch) }
// func (g *GoGit) OpenExistingLocalRepo(path string) error    { return OpenExistingLocalRepo(path) }

// func (g *GoGit) Clone(remote, local string) error                  { return Clone(remote, local) }
// func (g *GoGit) AddRemote(path, name, url string) error            { return AddRemote(path, name, url) }
// func (g *GoGit) CommitEmpty(path, msg string) (Commit, error)      { return CommitEmpty(path, msg) }
// func (g *GoGit) Push(path, branch string) error                    { return Push(path, branch) }
// func (g *GoGit) CreateBranch(path, from, name string) error        { return CreateBranch(path, from, name) }
// func (g *GoGit) ListBranches(path string) ([]string, error)        { return ListBranches(path) }
// func (g *GoGit) ListCommits(path, branch string) ([]Commit, error) { return ListCommits(path, branch) }
// func (g *GoGit) HasCommits(path string) (bool, error)              { return HasCommits(path) }

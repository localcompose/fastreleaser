package git

var ggg = &GoGit{}

func InitBare(path string) error { return ggg.InitBare(path) }

func Config(path, key, value string) error       { return ggg.Config(path, key, value) }
func InitNewLocalRepo(path, branch string) error { return ggg.InitNewLocalRepo(path, branch) }
func OpenExistingLocalRepo(path string) error    { return ggg.OpenExistingLocalRepo(path) }

func Clone(remote, local string) error                  { return ggg.Clone(remote, local) }
func AddRemote(path, name, url string) error            { return ggg.AddRemote(path, name, url) }
func CommitEmpty(path, msg string) (Commit, error)      { return ggg.CommitEmpty(path, msg) }
func Push(path, branch string) error                    { return ggg.Push(path, branch) }
func CreateBranch(path, from, name string) error        { return ggg.CreateBranch(path, from, name) }
func ListBranches(path string) ([]string, error)        { return ggg.ListBranches(path) }
func ListCommits(path, branch string) ([]Commit, error) { return ggg.ListCommits(path, branch) }
func HasCommits(path string) (bool, error)              { return ggg.HasCommits(path) }

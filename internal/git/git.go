package git

var Provider GitProvider

func init() {
	Provider = &GoGit{}
}

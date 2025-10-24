package git

// Commit represents minimal commit metadata.
type Commit struct {
	Hash        string
	Message     string
	AuthorName  string
	AuthorEmail string
	ParentHash  []string
}

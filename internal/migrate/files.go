package migrate

import "embed"

//go:embed sql/*.sql
var files embed.FS

// Files returns the embedded migration directory.
// Applied SQL is checksummed, so an applied file is not edited to add a comment.
func Files() embed.FS {
	return files
}

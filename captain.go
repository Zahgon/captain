package captain // import "github.com/harbur/captain"

// Debug can be turned on to enable debug mode.
var Debug bool

// StatusError provides error code and id
type StatusError struct {
	error  error
	status int
}

// Pre function executes commands on pre section before build
func Pre(app App) error { _ = "STUB: not implemented"; return nil }

// Post function executes commands on pre section after build
func Post(app App) error { _ = "STUB: not implemented"; return nil }

type BuildOptions struct {
	Config       Config
	Tag          string
	Force        bool
	All_branches bool
	Long_sha     bool
	Branch_tags  bool
	Commit_tags  bool
}

// Build function compiles the Containers of the project
func Build(opts BuildOptions) { _ = "STUB: not implemented"; return }

// For each App

// If no Git repo exist

// Perfoming [build latest]

// Execute Pre commands

// Build latest image

// Add additional user-defined Tag

// Skip build if there are no local changes and the commit is already built

// Performing [skip rev|tag rev@latest|tag rev@branch]

// Tag commit image

// Tag branch image

// Add additional user-defined Tag

// Performing [build latest|tag latest@rev|tag latest@branch]

// Execute Pre commands

// Build latest image

// Tag commit image

// Tag branch image

// Add additional user-defined Tag

// Execute Post commands

// Test function executes the tests of the project
func Test(opts BuildOptions) { _ = "STUB: not implemented"; return }

// Push function pushes the containers to the remote registry
func Push(opts BuildOptions) { _ = "STUB: not implemented"; return }

// If no Git repo exist

// Add additional user-defined Tag

// Pull function pulls the containers from the remote registry
func Pull(opts BuildOptions) { _ = "STUB: not implemented"; return }

// Add additional user-defined Tag

// Purge function purges the stale images
func Purge(opts BuildOptions) { _ = "STUB: not implemented"; return }

// For each App

// Retrieve the list of the existing Image tags

// Remove from the list: The latest image

// Remove from the list: The current commit-id

// Remove from the list: The working-dir git branches

// Proceed with deletion of Images

func SelfUpdate() { _ = "STUB: not implemented"; return }

// create binaries dir

// download new version

// grant excution to download version

func findLastVersion() string { _ = "STUB: not implemented"; return "" }

func downloadFile(filepath string, url string) error {
	_ = "STUB: not implemented"

	// Create the file
	return nil
}

// Get the data

// create and start bar

// create proxy reader

// and copy from pb reader

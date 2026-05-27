package captain // import "github.com/harbur/captain"

func getRevision(long_sha bool) string { _ = "STUB: not implemented"; return "" }

func getBranches(all_branches bool) []string {
	_ = "STUB: not implemented"
	// Labels (branches + tags)
	return nil
}

// Remove asterisk from branches list

// Branches list is separated by spaces. Let's put it in an array

// Git tag list is separated by multi-lines. Let's put it in an array

// Remove start of "heads/origin" if exist

// Remove start of "remotes/origin" if exist

// Replace all "/" with "."

// Replace all "~" with "."

func isDirty() bool { _ = "STUB: not implemented"; return false }

func isGit() bool { _ = "STUB: not implemented"; return false }

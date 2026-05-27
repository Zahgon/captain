package main

// Options that are passed by CLI are mapped here for consumption
type Options struct {
	debug     bool
	force     bool
	long_sha  bool
	namespace string
	config    string
	images    []string
	tag       string

	// Options to define the docker tags context
	all_branches bool
	branch_tags  bool
	commit_tags  bool
}

var options Options

func handleCmd() { _ = "STUB: not implemented"; return }

// Build everything before testing

// Build everything before pushing

func getNamespace() string { _ = "STUB: not implemented"; return "" }

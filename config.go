package captain // import "github.com/harbur/captain"

import (
	"path/filepath"

	"gopkg.in/yaml.v2"
)

// Config represents the information stored at captain.yml. It keeps information about images and unit tests.
type Config interface {
	FilterConfig(filter string) bool
	GetApp(app string) App
	GetApps() []App
}

type configV1 struct {
	Build  build
	Test   map[string][]string
	Images []string
	Root   []string
}

type build struct {
	Images map[string]string
}

type config map[string]App

var configOrder *yaml.MapSlice

// App struct
type App struct {
	Build     string
	Image     string
	Pre       []string
	Post      []string
	Test      []string
	Build_arg map[string]string
}

// configFile returns the file to read the config from.
// If the --config option was given,
// it will only use the given file.
func configFile(path string) string { _ = "STUB: not implemented"; return "" }

// readConfig will read the config file
// and return the created config.
func readConfig(filename string) *config { _ = "STUB: not implemented"; return nil }

// displaySyntaxError will display more information
// such as line and error type given an error and
// the data that was unmarshalled.
// Thanks to https://github.com/markpeek/packer/commit/5bf33a0e91b2318a40c42e9bf855dcc8dd4cdec5
func displaySyntaxError(data []byte, syntaxError error) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// unmarshal converts either JSON
// or YAML into a config object.
func unmarshal(data []byte) *config { _ = "STUB: not implemented"; return nil }

// We re-import it as MapSlice to keep order of apps

// NewConfig returns a new Config instance based on the reading the captain.yml
// file at path.
// Containers will be ordered so that they can be
// brought up and down with Docker.
func NewConfig(namespace, path string, forceOrder bool) Config {
	_ = "STUB: not implemented"
	return *new(Config)
}

// GetApps returns a list of Apps
func (c *config) GetApps() []App { _ = "STUB: not implemented"; return nil }

func (c *config) FilterConfig(filter string) bool { _ = "STUB: not implemented"; return false }

// GetApp returns App configuration
func (c *config) GetApp(app string) App { _ = "STUB: not implemented"; return *new(App) }

// Global list, how can I pass it to the visitor pattern?
var imagesMap = make(map[string]string)

func getDockerfiles(namespace string) map[string]string { _ = "STUB: not implemented"; return nil }

func visit(namespace string) filepath.WalkFunc {
	_ = "STUB: not implemented"
	return *new(filepath.WalkFunc)
}

// Filename is "Dockerfile" or has "Dockerfile." prefix and is not a directory

// Get Parent Dirname

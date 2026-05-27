package captain // import "github.com/harbur/captain"

const defaultEndpoint = "unix:///var/run/docker.sock"

var client *docker.Client

func init() {
	var err error
	client, err = docker.NewClientFromEnv()
	if err != nil {
		panic(err)
	}
}

type BuildArgSet struct {
	slice []docker.BuildArg
}

func buildImage(app App, tag string, force bool) error { _ = "STUB: not implemented"; return nil }

// Nasty issue with CircleCI https://github.com/docker/docker/issues/4897

// Create BuildArg set

// Use ~/.docker/ auth configuration if exists

func pushImage(image string, version string) error { _ = "STUB: not implemented"; return nil }

func pullImage(image string, version string) error { _ = "STUB: not implemented"; return nil }

func tagImage(app App, origin string, tag string) error { _ = "STUB: not implemented"; return nil }

func removeImage(name string) error { _ = "STUB: not implemented"; return nil }

/**
 * Retrieves a list of existing Images for the specific App.
 */
func getImages(app App) []docker.APIImages { _ = "STUB: not implemented"; return nil }

func imageExist(app App, tag string) bool { _ = "STUB: not implemented"; return false }

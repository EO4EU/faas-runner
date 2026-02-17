package payload

import (
	"eo4eu.eu/faas-runner/src/config"
)

// This is the interface fulfilled by any of the wrapper
// variants (python or jupyter). These interfaces are never
// actually used in the code, and exist simply for documentation
// purposes. Instead, both "payload/python.go" and "payload/jupyter.go"
// Implement two structs called "Installer" and "Wrapper", and
// for a given executable we compile only one of the files using
// build tags. For python we use -tags python and for jupyter
// we use -tags jupyter. Look up "golang build tags"

type IWrapper interface {
	Install(filePath string) error
	Format(filePath string) string // For showing to the user
	Exec([]config.PathSpec) ([]config.PathSpec, error)
}

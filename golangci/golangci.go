// Package golangci registers the globalwrites analyzer as a golangci-lint module plugin named globalwrites.
package golangci

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/newlix/globalwrites"
)

// golangci-lint's module plugin system finds a plugin only by this registration, made when the plugin's package is
// imported into its custom build.
func init() {
	register.Plugin("globalwrites", New)
}

// New returns the plugin. It takes no settings: any setting is an error, since the analyzer's one exception is the
// allow comment in the source.
func New(settings any) (register.LinterPlugin, error) {
	if _, err := register.DecodeSettings[struct{}](settings); err != nil {
		return nil, err
	}
	return plugin{}, nil
}

type plugin struct{}

func (plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{globalwrites.Analyzer}, nil
}

// GetLoadMode asks for type information: the analyzer resolves each written name to its variable.
func (plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

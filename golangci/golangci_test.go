package golangci_test

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"

	"github.com/newlix/globalwrites"
	_ "github.com/newlix/globalwrites/golangci"
)

func TestThePluginIsRegisteredWithTheAnalyzerAndTypeInformation(t *testing.T) {
	newPlugin, err := register.GetPlugin("globalwrites")
	if err != nil {
		t.Fatal(err)
	}
	plugin, err := newPlugin(nil)
	if err != nil {
		t.Fatalf("New(nil): %v", err)
	}
	analyzers, err := plugin.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if len(analyzers) != 1 || analyzers[0] != globalwrites.Analyzer {
		t.Errorf("BuildAnalyzers() = %v, want [globalwrites.Analyzer]", analyzers)
	}
	if got := plugin.GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode() = %q, want %q", got, register.LoadModeTypesInfo)
	}
}

func TestThePluginRefusesSettings(t *testing.T) {
	newPlugin, err := register.GetPlugin("globalwrites")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newPlugin(map[string]any{"exclude": []string{"x"}}); err == nil {
		t.Error(`New({"exclude": ["x"]}) gave no error, want one: the plugin takes no settings`)
	}
}

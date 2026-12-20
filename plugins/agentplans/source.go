package agentplans

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/ghmeier/operator/internal/config"
	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/internal/shell"
)

type source struct {
	command []string
	// directory is where the documents are kept within a checkout. It is empty when the program keeps them elsewhere.
	directory     string
	statusRefusal string
	checks        []plugin.Check
}

func aplSource() source {
	return source{
		command:       []string{"apl"},
		directory:     ".apl",
		statusRefusal: "changing a status needs apl " + minimumStatusVersion.String() + " or later",
		checks:        aplChecks(),
	}
}

func sourceFrom(command []string, resolvePath func(path string) (string, error)) (source, error) {
	if command == nil {
		return aplSource(), nil
	}
	const setting = "[" + pluginName + "] command"
	if len(command) == 0 || command[0] == "" {
		return source{}, fmt.Errorf("%s must start with a program", setting)
	}
	resolved, err := config.ResolveCommand(command, resolvePath)
	if err != nil {
		return source{}, fmt.Errorf("%s: %w", setting, err)
	}
	return source{
		command:       resolved,
		statusRefusal: setting + " cannot change a status",
		checks: []plugin.Check{{Title: setting, Run: func() []plugin.Finding {
			return []plugin.Finding{plugin.ExecutableFinding(setting, resolved[0])}
		}}},
	}, nil
}

func (checkout checkout) run(arguments ...string) ([]byte, error) {
	return shell.RunIn(checkout.path, append(slices.Clone(checkout.source.command), arguments...)...)
}

func (checkout checkout) documentPath(doc Doc) string {
	if filepath.IsAbs(doc.Path) {
		return doc.Path
	}
	return filepath.Join(checkout.path, checkout.source.directory, doc.File)
}

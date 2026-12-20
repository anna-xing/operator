package agentsessions

import (
	"cmp"
	"fmt"

	"github.com/ghmeier/operator/internal/config"
)

const (
	defaultProviderName = "claude"
	defaultRelayModel   = "haiku"
	defaultMark         = "🤖"
)

type settings struct {
	command       []string
	providerName  string
	relayModel    string
	windowCommand []string
	chat          bool
	mark          string
}

func loadSettings(decodeSection func(name string, target any) error, resolvePath func(path string) (string, error)) (settings, error) {
	var section struct {
		Command       []string  `toml:"command"`
		Provider      string    `toml:"provider"`
		RelayModel    *string   `toml:"relay_model"`
		WindowCommand *[]string `toml:"window_command"`
		Chat          bool      `toml:"chat"`
		Mark          *string   `toml:"mark"`
	}
	if err := decodeSection(pluginName, &section); err != nil {
		return settings{}, err
	}
	loaded := settings{providerName: cmp.Or(section.Provider, defaultProviderName), relayModel: defaultRelayModel, chat: section.Chat, mark: defaultMark}
	if section.Mark != nil {
		loaded.mark = *section.Mark
	}
	if section.RelayModel != nil {
		loaded.relayModel = *section.RelayModel
	}
	if loaded.relayModel == "" {
		return settings{}, fmt.Errorf("[%s] relay_model must name a model, such as %q", pluginName, defaultRelayModel)
	}
	if section.WindowCommand != nil {
		windowCommand := *section.WindowCommand
		if len(windowCommand) == 0 || windowCommand[0] == "" {
			return settings{}, fmt.Errorf("[%s] window_command must start with the program that opens the window; leave it out to turn start_session off", pluginName)
		}
		loaded.windowCommand = windowCommand
	}
	command, err := config.ResolveCommand(section.Command, resolvePath)
	if err != nil {
		return settings{}, fmt.Errorf("[%s] command: %w", pluginName, err)
	}
	loaded.command = command
	return loaded, nil
}

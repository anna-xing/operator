package agentsessions

import (
	"context"

	"github.com/ghmeier/operator/internal/registry"
)

type Provider interface {
	Sessions() ([]Session, error)
	Send(session Session, message string) error
	StartCommand(name, prompt string) []string
}

type chatProvider interface {
	Watch(ctx context.Context, session Session, update func(ChatUpdate)) error
}

type toolServerReacher interface{ ReachesToolServer() bool }

func reachesToolServer(provider Provider) bool {
	reacher, says := provider.(toolServerReacher)
	return !says || reacher.ReachesToolServer()
}

type ProviderSettings struct {
	Command       []string
	RelayModel    string
	ToolServerURL string
}

type ProviderFactory func(settings ProviderSettings) (Provider, error)

var providers = registry.New[ProviderFactory](pluginName, "agent session provider")

func RegisterProvider(name string, factory ProviderFactory) {
	providers.Register(name, factory)
}

func newProvider(name string, settings ProviderSettings) (Provider, error) {
	factory, err := providers.Lookup(name)
	if err != nil {
		return nil, err
	}
	return factory(settings)
}

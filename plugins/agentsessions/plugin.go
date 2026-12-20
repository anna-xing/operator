package agentsessions

import (
	"flag"
	"fmt"
	"time"

	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/plugins/agentplans"
	"github.com/ghmeier/operator/plugins/pullrequests"
)

const pluginName = "agent_sessions"

func init() {
	plugin.Register(&agentSessionsPlugin{now: time.Now})
}

type agentSessionsPlugin struct {
	now func() time.Time
}

func (*agentSessionsPlugin) Name() string { return pluginName }

func (*agentSessionsPlugin) Description() string {
	return "shows the agent session working on each pull request and each plan, and sends it messages; needs the session provider's program on the PATH."
}

var adviceSources plugin.AdviceSources

func RegisterAdvice(advice func() []plugin.Finding) {
	adviceSources.Register(advice)
}

func (*agentSessionsPlugin) Advice() []plugin.Finding { return adviceSources.Advice() }

func windowCommandCheck(windowCommand []string) plugin.Check {
	return plugin.Check{Title: "[agent_sessions] window_command", Run: func() []plugin.Finding {
		return []plugin.Finding{plugin.ExecutableFinding("[agent_sessions] window_command", windowCommand[0])}
	}}
}

func (*agentSessionsPlugin) Flags(*flag.FlagSet) {}

func (sessions *agentSessionsPlugin) Setup(host *plugin.Host) error {
	settings, err := loadSettings(host.Section, host.ResolvePath)
	if err != nil {
		return err
	}
	provider, err := newProvider(settings.providerName, ProviderSettings{Command: settings.command, RelayModel: settings.relayModel, ToolServerURL: host.ToolServerURL()})
	if err != nil {
		return err
	}
	host.AddChecksOf(provider)
	chat, canChat := provider.(chatProvider)
	if settings.chat && !canChat {
		return fmt.Errorf("[%s] the provider cannot follow a conversation; leave out chat", pluginName)
	}
	answersByTool := reachesToolServer(provider)
	if host.ToolServerURL() != "" && answersByTool {
		provider = replyLineProvider{Provider: provider}
	}
	provider = watchReplies(provider, host.Publish, sessions.now())
	starter := newSessionStarter(provider, settings.windowCommand, sessions.now)
	starter.answersByTool = answersByTool
	for _, tool := range tools(host, provider) {
		host.AddTool(tool)
	}
	if host.Enabled(pullrequests.BoardName) || host.Enabled(agentplans.BoardName) {
		if len(settings.windowCommand) > 0 {
			host.AddCheck(windowCommandCheck(settings.windowCommand))
		}
		host.AddTool(starter.tool())
	}
	addActions := func(boardName, openKey string, topicOf func(row plugin.Row) topic) {
		if settings.chat {
			host.AddAction(boardName, chatAction(provider, chat, topicOf))
		} else {
			host.AddAction(boardName, messageAction(provider, topicOf))
		}
		host.AddAction(boardName, commentAction(provider))
		host.AddAction(boardName, openAction(openKey))
	}
	if host.Enabled(pullrequests.BoardName) {
		host.AddColumn(pullrequests.BoardName, pullRequestColumn(provider, settings.mark))
		addActions(pullrequests.BoardName, "s", pullRequestTopic)
	}
	if host.Enabled(agentplans.BoardName) {
		host.AddColumn(agentplans.BoardName, planColumn(provider, settings.mark))
		addActions(agentplans.BoardName, "o", documentTopic)
	}
	return nil
}

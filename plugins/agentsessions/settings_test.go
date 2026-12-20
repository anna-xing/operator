package agentsessions

import (
	"strings"
	"testing"

	"github.com/ghmeier/operator/internal/config/configtest"
)

func settingsFrom(t *testing.T, text string) (settings, error) {
	t.Helper()
	file := configtest.Load(t, text)
	return loadSettings(file.Section, func(path string) (string, error) { return "/resolved/" + path, nil })
}

func TestSettingsDefaultToTheClaudeProviderAndTheHaikuRelayWhenTheTableIsMissing(t *testing.T) {
	loaded, err := settingsFrom(t, "")

	if err != nil || loaded.providerName != "claude" || loaded.relayModel != "haiku" {
		t.Fatalf("settings = %+v, error = %v", loaded, err)
	}
}

func TestSettingsReadTheProviderAndTheRelayModel(t *testing.T) {
	loaded, err := settingsFrom(t, "[agent_sessions]\nprovider = \"other\"\nrelay_model = \"sonnet\"\n")

	if err != nil || loaded.providerName != "other" || loaded.relayModel != "sonnet" {
		t.Fatalf("settings = %+v, error = %v", loaded, err)
	}
}

func TestSettingsRejectAnEmptyRelayModelNamingTheTableAndKey(t *testing.T) {
	_, err := settingsFrom(t, "[agent_sessions]\nrelay_model = \"\"\n")

	if err == nil || !strings.Contains(err.Error(), "[agent_sessions] relay_model") {
		t.Fatalf("error = %v", err)
	}
}

func TestSettingsReadTheWindowCommandAndLeaveItEmptyByDefault(t *testing.T) {
	configured, err := settingsFrom(t, "[agent_sessions]\nwindow_command = [\"kitty\", \"@\", \"launch\"]\n")
	missing, missingErr := settingsFrom(t, "")

	if err != nil || strings.Join(configured.windowCommand, " ") != "kitty @ launch" {
		t.Fatalf("settings = %+v, error = %v", configured, err)
	}
	if missingErr != nil || len(missing.windowCommand) != 0 {
		t.Fatalf("settings = %+v, error = %v", missing, missingErr)
	}
}

func TestSettingsRejectAWindowCommandWithoutAProgramNamingTheTableAndKey(t *testing.T) {
	for name, value := range map[string]string{"an empty list": "[]", "an empty first entry": `["", "launch"]`} {
		t.Run(name, func(t *testing.T) {
			_, err := settingsFrom(t, "[agent_sessions]\nwindow_command = "+value+"\n")

			if err == nil || !strings.Contains(err.Error(), "[agent_sessions] window_command") {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestSettingsResolveACommandThatIsAPathAndLeaveANameForThePath(t *testing.T) {
	for configured, expected := range map[string]string{`["bin/agents", "--team"]`: "/resolved/bin/agents --team", `["agents"]`: "agents"} {
		loaded, err := settingsFrom(t, "[agent_sessions]\ncommand = "+configured+"\n")

		if err != nil || strings.Join(loaded.command, " ") != expected {
			t.Errorf("command = %q, error = %v", loaded.command, err)
		}
	}
}

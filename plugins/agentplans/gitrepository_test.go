package agentplans

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type gitRepository struct {
	t         *testing.T
	directory string
	clock     time.Time
}

func isolatedGit(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "Test Author", "GIT_AUTHOR_EMAIL": "author@example.test",
		"GIT_COMMITTER_NAME": "Test Author", "GIT_COMMITTER_EMAIL": "author@example.test",
		"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "commit.gpgsign", "GIT_CONFIG_VALUE_0": "false",
	} {
		t.Setenv(name, value)
	}
}

func newGitRepository(t *testing.T, directory string) *gitRepository {
	t.Helper()
	isolatedGit(t)
	repository := &gitRepository{t: t, directory: directory, clock: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	repository.run("init", "--quiet", "-b", "main")
	return repository
}

func (repository *gitRepository) run(arguments ...string) string {
	repository.t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = repository.directory
	output, err := command.CombinedOutput()
	if err != nil {
		repository.t.Fatalf("git %s: %v\n%s", strings.Join(arguments, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

func (repository *gitRepository) commit(path, content string) string {
	repository.t.Helper()
	repository.clock = repository.clock.Add(time.Hour)
	stamp := repository.clock.Format(time.RFC3339)
	repository.t.Setenv("GIT_AUTHOR_DATE", stamp)
	repository.t.Setenv("GIT_COMMITTER_DATE", stamp)
	if err := os.WriteFile(filepath.Join(repository.directory, path), []byte(content+"\n"), 0o644); err != nil {
		repository.t.Fatal(err)
	}
	repository.run("add", path)
	repository.run("commit", "--quiet", "-m", fmt.Sprintf("change %s", path))
	return repository.run("rev-parse", "HEAD")
}

func (repository *gitRepository) branchWithCommit(name, path, content string) string {
	repository.t.Helper()
	repository.run("switch", "--quiet", "--create", name)
	commit := repository.commit(path, content)
	repository.run("switch", "--quiet", "main")
	return commit
}

func (repository *gitRepository) commitOnBranch(name, path, content string) string {
	repository.t.Helper()
	repository.run("switch", "--quiet", name)
	commit := repository.commit(path, content)
	repository.run("switch", "--quiet", "main")
	return commit
}

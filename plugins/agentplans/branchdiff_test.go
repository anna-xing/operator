package agentplans

import (
	"errors"
	"strings"
	"testing"
)

type branchRangeCase struct {
	name      string
	arrange   func(repository *gitRepository) (branch, commit, start, end string)
	wantError error
}

func TestBranchRangeFindsWhereEachKindOfBranchStarted(t *testing.T) {
	cases := []branchRangeCase{
		{name: "a branch that is not merged", arrange: func(repository *gitRepository) (string, string, string, string) {
			start := repository.commit("base.txt", "base")
			end := repository.branchWithCommit("feature", "feature.txt", "feature")
			repository.commit("later.txt", "later")
			return "feature", end, start, end
		}},
		{name: "a branch that is not merged while local main is behind origin", arrange: func(repository *gitRepository) (string, string, string, string) {
			repository.commit("base.txt", "base")
			remote := t.TempDir()
			repository.run("init", "--quiet", "--bare", "-b", "main", remote)
			repository.run("remote", "add", "origin", remote)
			start := repository.commit("ahead.txt", "ahead")
			repository.run("push", "--quiet", "origin", "main")
			repository.run("remote", "set-head", "origin", "main")
			repository.run("branch", "feature")
			repository.run("reset", "--quiet", "--hard", "HEAD~1")
			repository.run("switch", "--quiet", "feature")
			end := repository.commit("feature.txt", "feature")
			repository.run("switch", "--quiet", "main")
			return "feature", end, start, end
		}},
		{name: "a branch that was fast-forwarded after which main moved on", arrange: func(repository *gitRepository) (string, string, string, string) {
			start := repository.commit("base.txt", "base")
			end := repository.branchWithCommit("feature", "feature.txt", "feature")
			repository.run("merge", "--quiet", "--ff-only", "feature")
			repository.commit("later.txt", "later")
			return "feature", end, start, end
		}},
		{name: "a branch that was merged with a merge commit", arrange: func(repository *gitRepository) (string, string, string, string) {
			start := repository.commit("base.txt", "base")
			end := repository.branchWithCommit("feature", "feature.txt", "feature")
			repository.commit("other.txt", "other")
			repository.run("merge", "--quiet", "--no-ff", "-m", "merge feature", "feature")
			return "feature", end, start, end
		}},
		{name: "a merged branch whose local branch was deleted", arrange: func(repository *gitRepository) (string, string, string, string) {
			start := repository.commit("base.txt", "base")
			end := repository.branchWithCommit("feature", "feature.txt", "feature")
			repository.commit("other.txt", "other")
			repository.run("merge", "--quiet", "--no-ff", "-m", "merge feature", "feature")
			repository.run("branch", "--quiet", "-D", "feature")
			return "feature", end, start, end
		}},
		{name: "a fast-forwarded branch whose reflog entry is gone", wantError: errStartUnknown, arrange: func(repository *gitRepository) (string, string, string, string) {
			repository.commit("base.txt", "base")
			end := repository.branchWithCommit("feature", "feature.txt", "feature")
			repository.run("merge", "--quiet", "--ff-only", "feature")
			repository.run("reflog", "expire", "--expire=all", "--all")
			return "feature", end, "", ""
		}},
		{name: "a commit that is not in the checkout", wantError: errCommitsNotInCheckout, arrange: func(repository *gitRepository) (string, string, string, string) {
			repository.commit("base.txt", "base")
			return "gone", strings.Repeat("0123456789", 4), "", ""
		}},
	}
	for _, example := range cases {
		t.Run(example.name, func(t *testing.T) {
			repository := newGitRepository(t, t.TempDir())
			branch, commit, wantStart, wantEnd := example.arrange(repository)

			start, end, err := branchRange(repository.directory, branch, commit)

			if !errors.Is(err, example.wantError) {
				t.Fatalf("error = %v, expected %v", err, example.wantError)
			}
			if start != wantStart || end != wantEnd {
				t.Fatalf("range = %s..%s, expected %s..%s", start, end, wantStart, wantEnd)
			}
		})
	}
}

func TestReadBranchDiffUsesPrefixesThePersonsGitSettingsCannotChange(t *testing.T) {
	repository := newGitRepository(t, t.TempDir())
	repository.commit("base.txt", "base")
	end := repository.branchWithCommit("feature", "feature.txt", "feature")
	repository.run("config", "diff.noprefix", "true")

	text, _, err := readBranchDiff(repository.directory, "feature", end)

	if err != nil || !strings.Contains(text, "diff --git a/feature.txt b/feature.txt") {
		t.Fatalf("diff = %q, error = %v", text, err)
	}
}

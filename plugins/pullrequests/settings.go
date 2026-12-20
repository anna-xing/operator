package pullrequests

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

const (
	defaultProviderName = "github"
	defaultCloneRoot    = "~/git"
)

type boardSettings struct {
	ProviderName  string
	CloneRoot     string
	Order         []tier
	AgentTiers    []tier
	Hidden        []string
	HiddenFilters []string
}

var defaultAgentTiers = []tier{tierMyDrafts, tierMyAwaitingReview, tierMyReviewed}

func DefaultAgentTierNames() []string {
	names := make([]string, len(defaultAgentTiers))
	for index, name := range defaultAgentTiers {
		names[index] = string(name)
	}
	return names
}

func loadSettings(decodeSection SectionDecoder, resolvePath func(path string) (string, error)) (boardSettings, error) {
	var section struct {
		Provider      string    `toml:"provider"`
		CloneRoot     string    `toml:"clone_root"`
		Order         []string  `toml:"order"`
		AgentTiers    *[]string `toml:"agent_tiers"`
		Hidden        []string  `toml:"hidden_columns"`
		HiddenFilters []string  `toml:"hidden_filters"`
		Repositories  any       `toml:"repositories"`
		ReviewTeam    any       `toml:"review_team"`
	}
	if err := decodeSection(pluginName, &section); err != nil {
		return boardSettings{}, err
	}
	providerName := cmp.Or(section.Provider, defaultProviderName)
	if section.Repositories != nil {
		return boardSettings{}, movedKeyError("repositories", providerName)
	}
	if section.ReviewTeam != nil {
		return boardSettings{}, movedKeyError("review_team", providerName)
	}
	cloneRoot, err := resolvePath(cmp.Or(section.CloneRoot, defaultCloneRoot))
	if err != nil {
		return boardSettings{}, fmt.Errorf("[%s] clone_root: %w", pluginName, err)
	}
	order, err := parseTiers("order", section.Order)
	if err != nil {
		return boardSettings{}, err
	}
	agentTiers := slices.Clone(defaultAgentTiers)
	if section.AgentTiers != nil {
		if agentTiers, err = parseTiers("agent_tiers", *section.AgentTiers); err != nil {
			return boardSettings{}, err
		}
	}
	if err := checkColumnNames(section.Hidden); err != nil {
		return boardSettings{}, err
	}
	if err := checkNames("hidden_filters", "filter", section.HiddenFilters, []string{repositoriesFacet, authorsFacet, labelsFacet}); err != nil {
		return boardSettings{}, err
	}
	return boardSettings{ProviderName: providerName, CloneRoot: cloneRoot, Order: order, AgentTiers: agentTiers, Hidden: section.Hidden, HiddenFilters: section.HiddenFilters}, nil
}

func checkColumnNames(names []string) error {
	var headers []string
	for _, column := range (&pullRequestBoard{}).columns() {
		headers = append(headers, column.Header)
	}
	return checkNames("hidden_columns", "column", names, headers)
}

func checkNames(key, noun string, names, known []string) error {
	for _, name := range names {
		if !slices.Contains(known, name) {
			return fmt.Errorf("[%s] %s: %q is not a %s; the %ss are %s", pluginName, key, name, noun, noun, strings.Join(known, ", "))
		}
	}
	return nil
}

func CheckTierNames(table, key string, names []string) error {
	for position, name := range names {
		if !slices.Contains(allTiers, tier(name)) {
			return fmt.Errorf("[%s] %s: %q is not a tier; the tiers are %s", table, key, name, strings.Join(TierNames(), ", "))
		}
		if slices.Contains(names[:position], name) {
			return fmt.Errorf("[%s] %s: %q is listed more than once; the tiers are %s", table, key, name, strings.Join(TierNames(), ", "))
		}
	}
	return nil
}

func parseTiers(key string, names []string) ([]tier, error) {
	if err := CheckTierNames(pluginName, key, names); err != nil {
		return nil, err
	}
	var tiers []tier
	for _, name := range names {
		tiers = append(tiers, tier(name))
	}
	return tiers, nil
}

func movedKeyError(key, providerName string) error {
	return fmt.Errorf("[%s] %s now belongs under [%s], the table named after the provider", pluginName, key, providerName)
}

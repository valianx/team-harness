package main

// Tests for the per-provider cost-tiering layer (issue #424):
//
//  AC-1 [automated]: curated provider->tier->family map sourced from one
//                    checked-in map, no per-agent hardcoding.
//  AC-3 [automated]: ragged-tier fallback resolves to the nearest cheaper
//                    neighbor, never a previous-generation backfill.
//  AC-7 [automated]: resolveActiveTierProvider precedence — flag > persisted
//                    config > absent (model-less baseline); unknown provider
//                    fails closed.
//  AC-8 [automated]: Go and Node consume one catalog and exercise the
//                    same independent transformation fixtures.

import (
	"os"
	"slices"
	"testing"
)

// ---------------------------------------------------------------------------
// AC-1: curated map content
// ---------------------------------------------------------------------------

func TestProviderTierMaps_AnthropicValues_AC1(t *testing.T) {
	wantFamily := map[string]string{
		"default": "claude-opus",
		"medium":  "claude-sonnet",
		"low":     "claude-haiku",
	}
	assertTierMapEquals(t, "providerTierFamily[anthropic]", providerTierFamily["anthropic"], wantFamily)

	wantConcrete := map[string]string{
		"default": "claude-opus-5-5",
		"medium":  "claude-sonnet-5-5",
		"low":     "claude-haiku-5-5",
	}
	assertTierMapEquals(t, "providerTierConcrete[anthropic]", providerTierConcrete["anthropic"], wantConcrete)
}

func assertTierMapEquals(t *testing.T, label string, got, want map[string]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: got %d entries, want %d (got=%v want=%v)", label, len(got), len(want), got, want)
	}
	for tier, wantVal := range want {
		if gotVal := got[tier]; gotVal != wantVal {
			t.Errorf("%s[%q] = %q, want %q", label, tier, gotVal, wantVal)
		}
	}
}

// ---------------------------------------------------------------------------
// AC-3: ragged-tier fallback (nearest cheaper neighbor)
// ---------------------------------------------------------------------------

// TestResolveTierMap_RaggedFallback_AC3 exercises the fallback against a
// synthetic ragged provider (not the real curated map) so the AC-3 contract
// is not coupled to whichever real provider ships next.
func TestResolveTierMap_RaggedFallback_AC3(t *testing.T) {
	ragged := map[string]map[string]string{
		"onlydefault": {"default": "big-model"},
		"missingmid":  {"default": "big-model", "low": "small-model"},
		"full":        {"default": "d", "medium": "m", "low": "l"},
	}

	tests := []struct {
		name     string
		provider string
		tier     string
		want     string
		wantOK   bool
	}{
		{"low falls back to the only populated tier (default)", "onlydefault", "low", "big-model", true},
		{"medium falls back to the only populated tier (default)", "onlydefault", "medium", "big-model", true},
		{"default resolves directly when present", "onlydefault", "default", "big-model", true},
		{"medium falls back to low (cheaper), never back to default", "missingmid", "medium", "small-model", true},
		{"low resolves directly when present", "full", "low", "l", true},
		{"unknown provider", "ghost", "default", "", false},
		{"unknown tier", "full", "premium", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveTierMap(ragged, tc.provider, tc.tier)
			if ok != tc.wantOK || got != tc.want {
				t.Errorf("resolveTierMap(%q, %q) = (%q, %v), want (%q, %v)",
					tc.provider, tc.tier, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

// TestResolveTierMap_WorstCaseOneModelServesAllTiers_AC3 asserts the explicit
// AC-3 worst case: a provider curated with only its most expensive tier still
// resolves every tier request (medium, low) to that one model, rather than
// leaving the cheaper tiers unresolved.
func TestResolveTierMap_WorstCaseOneModelServesAllTiers_AC3(t *testing.T) {
	tiers := map[string]map[string]string{
		"x": {"default": "only-model"},
	}
	for _, tier := range []string{"default", "medium", "low"} {
		got, ok := resolveTierMap(tiers, "x", tier)
		if !ok || got != "only-model" {
			t.Errorf("resolveTierMap(%q) = (%q, %v), want (%q, true) — one curated model must serve every tier", tier, got, ok, "only-model")
		}
	}
}

// TestResolveTierMap_PrefersCheaperOverMoreExpensive_AC3 asserts that when
// BOTH a cheaper and a more-expensive neighbor are available, the cheaper one
// wins — the more-expensive fallback is strictly a last resort.
func TestResolveTierMap_PrefersCheaperOverMoreExpensive_AC3(t *testing.T) {
	tiers := map[string]map[string]string{
		"x": {"default": "expensive", "low": "cheap"}, // "medium" absent
	}
	got, ok := resolveTierMap(tiers, "x", "medium")
	if !ok || got != "cheap" {
		t.Errorf("resolveTierMap(medium) = (%q, %v), want (%q, true) — cheaper neighbor (low) must win over the more expensive one (default)", got, ok, "cheap")
	}
}

// ---------------------------------------------------------------------------
// AC-7: resolveActiveTierProvider precedence + fail-closed validation
// ---------------------------------------------------------------------------

func TestResolveActiveTierProvider_FlagTakesPrecedence_AC7(t *testing.T) {
	prevRuntime, prevFlag, prevFlagSet := runtimeFlag, opencodeTierFlag, opencodeTierFlagSet
	defer func() { runtimeFlag, opencodeTierFlag, opencodeTierFlagSet = prevRuntime, prevFlag, prevFlagSet }()

	runtimeFlag = "opencode"
	opencodeTierFlag = "anthropic"
	opencodeTierFlagSet = true

	placer := newOpencodePlacerAt(t.TempDir())
	got, err := resolveActiveTierProvider(placer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "anthropic" {
		t.Errorf("resolveActiveTierProvider() = %q, want %q (flag precedence)", got, "anthropic")
	}
}

func TestResolveActiveTierProvider_AbsentEverywhereIsModelLess_AC7(t *testing.T) {
	prevRuntime, prevFlag, prevFlagSet := runtimeFlag, opencodeTierFlag, opencodeTierFlagSet
	defer func() { runtimeFlag, opencodeTierFlag, opencodeTierFlagSet = prevRuntime, prevFlag, prevFlagSet }()

	runtimeFlag = "opencode"
	opencodeTierFlag = ""
	opencodeTierFlagSet = false // flag never passed (distinct from an explicit empty)

	placer := newOpencodePlacerAt(t.TempDir())
	got, err := resolveActiveTierProvider(placer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("resolveActiveTierProvider() = %q, want \"\" (absent flag + absent config = model-less baseline)", got)
	}
}

// TestSelectTransform_ClaudeCodeRuntimeIsAlwaysModelLess_AC7 asserts the
// runtime gate lives in selectTransform (not resolveActiveTierProvider,
// which only resolves precedence given a placer): the claude-code runtime
// never tiers, even when --opencode-tier happens to be set.
func TestSelectTransform_ClaudeCodeRuntimeIsAlwaysModelLess_AC7(t *testing.T) {
	prevRuntime, prevFlag, prevFlagSet := runtimeFlag, opencodeTierFlag, opencodeTierFlagSet
	defer func() { runtimeFlag, opencodeTierFlag, opencodeTierFlagSet = prevRuntime, prevFlag, prevFlagSet }()

	runtimeFlag = "claude-code"
	opencodeTierFlag = "anthropic" // even if set, claude-code never tiers
	opencodeTierFlagSet = true

	placer := newOpencodePlacerAt(t.TempDir())
	transform, err := selectTransform(placer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if transform != nil {
		t.Error("selectTransform() returned a non-nil transform for the claude-code runtime — claude-code must use identity (nil)")
	}
}

func TestResolveActiveTierProvider_UnknownProviderFailsClosed_AC7(t *testing.T) {
	prevRuntime, prevFlag, prevFlagSet := runtimeFlag, opencodeTierFlag, opencodeTierFlagSet
	defer func() { runtimeFlag, opencodeTierFlag, opencodeTierFlagSet = prevRuntime, prevFlag, prevFlagSet }()

	runtimeFlag = "opencode"
	opencodeTierFlag = "not-a-real-provider"
	opencodeTierFlagSet = true

	placer := newOpencodePlacerAt(t.TempDir())
	_, err := resolveActiveTierProvider(placer)
	if err == nil {
		t.Error("resolveActiveTierProvider() with an unrecognized provider should fail closed (return an error), got nil")
	}
}

func TestResolveActiveTierProvider_PersistedConfigReadOnRerun_AC7(t *testing.T) {
	prevRuntime, prevFlag, prevFlagSet := runtimeFlag, opencodeTierFlag, opencodeTierFlagSet
	defer func() { runtimeFlag, opencodeTierFlag, opencodeTierFlagSet = prevRuntime, prevFlag, prevFlagSet }()

	runtimeFlag = "opencode"
	opencodeTierFlag = ""       // no flag on this re-run — must read the persisted value
	opencodeTierFlagSet = false // flag never passed (distinct from an explicit empty)

	configRoot := t.TempDir()
	cfgPath := opencodeSettingsConfigPath(configRoot)
	if err := os.WriteFile(cfgPath, []byte(`{"opencode.cost_tier_provider":"anthropic"}`), 0o600); err != nil {
		t.Fatalf("write fixture config: %v", err)
	}

	placer := newOpencodePlacerAt(configRoot)
	got, err := resolveActiveTierProvider(placer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "anthropic" {
		t.Errorf("resolveActiveTierProvider() = %q, want %q (persisted config read on re-run)", got, "anthropic")
	}
}

// TestResolveActiveTierProvider_ExplicitEmptyFlagOverridesPersisted_AC7 is the
// regression guard for the precedence bug: an operator passing
// "--opencode-tier=" explicitly (clearing back to baseline) is
// indistinguishable from "the flag was never passed" by value alone — both
// leave opencodeTierFlag == "". Without opencodeTierFlagSet, the code falls
// through to the persisted-config fallback and silently re-applies the old
// provider instead of honoring the explicit clear.
func TestResolveActiveTierProvider_ExplicitEmptyFlagOverridesPersisted_AC7(t *testing.T) {
	prevRuntime, prevFlag, prevFlagSet := runtimeFlag, opencodeTierFlag, opencodeTierFlagSet
	defer func() { runtimeFlag, opencodeTierFlag, opencodeTierFlagSet = prevRuntime, prevFlag, prevFlagSet }()

	runtimeFlag = "opencode"

	// Simulate the operator passing "--opencode-tier=" explicitly.
	parseDispatchFlags([]string{"--opencode-tier="})

	configRoot := t.TempDir()
	cfgPath := opencodeSettingsConfigPath(configRoot)
	if err := os.WriteFile(cfgPath, []byte(`{"opencode.cost_tier_provider":"anthropic"}`), 0o600); err != nil {
		t.Fatalf("write fixture config: %v", err)
	}

	placer := newOpencodePlacerAt(configRoot)
	got, err := resolveActiveTierProvider(placer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("resolveActiveTierProvider() = %q, want \"\" (an explicit empty flag must win outright over a non-empty persisted value)", got)
	}
}

// ---------------------------------------------------------------------------
// Direct coverage: resolveFamilyForTier / resolveConcreteForTier
// ---------------------------------------------------------------------------
//
// resolveFamilyForTier has no production caller (resolveTieredModel only uses
// its sibling resolveConcreteForTier) but the JS port directly unit-tests it
// (tools/harness-migrate/test_harness_migrate.mjs) for Go/JS multi-site
// symmetry. These cases mirror that JS test.

// TestResolveFamilyForTier_KnownProviderAndTier verifies the curated map
// resolves directly for a populated (provider, tier) pair — mirrors the JS
// assertion `resolveFamilyForTier("anthropic", "default") === "claude-opus"`.
func TestResolveFamilyForTier_KnownProviderAndTier(t *testing.T) {
	got, ok := resolveFamilyForTier("anthropic", "default")
	if !ok || got != "claude-opus" {
		t.Errorf("resolveFamilyForTier(anthropic, default) = (%q, %v), want (%q, true)", got, ok, "claude-opus")
	}
}

// TestResolveFamilyForTier_UnknownProviderFailsClosed verifies that an
// unrecognized provider returns ok=false rather than a guessed family.
func TestResolveFamilyForTier_UnknownProviderFailsClosed(t *testing.T) {
	got, ok := resolveFamilyForTier("no-such-provider", "default")
	if ok || got != "" {
		t.Errorf("resolveFamilyForTier(no-such-provider, default) = (%q, %v), want (\"\", false)", got, ok)
	}
}

func TestProviderTierMaps_Catalog_AC8(t *testing.T) {
	for alias, want := range map[string]string{
		"opus":           "anthropic/claude-opus-5-5",
		"anthropic/opus": "anthropic/claude-opus-5-5",
		"custom":         "anthropic/custom",
	} {
		if got := toProviderPrefixedModel(alias); got != want {
			t.Errorf("prefix %q: got %q, want %q", alias, got, want)
		}
	}
	if !slices.Equal(tierOrder, []string{"default", "medium", "low"}) {
		t.Fatalf("unexpected tier order: %v", tierOrder)
	}
	assertTierMapEquals(t, "aliases", ccModelAliasToTier, map[string]string{
		"opus": "default", "sonnet": "medium", "haiku": "low",
	})
	if len(providerTierFamily) == 0 || len(providerTierFamily) != len(providerTierConcrete) {
		t.Fatal("expected matching provider sets")
	}
	for provider, families := range providerTierFamily {
		models := providerTierConcrete[provider]
		if len(families) == 0 || len(families) != len(models) {
			t.Errorf("inconsistent tier sets for %s", provider)
		}
		for tier, family := range families {
			if !slices.Contains(tierOrder, tier) || family == "" || models[tier] == "" {
				t.Errorf("invalid or missing mapping for %s/%s", provider, tier)
			}
		}
	}
}

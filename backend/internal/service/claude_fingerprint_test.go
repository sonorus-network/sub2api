//go:build unit

package service

import (
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/stretchr/testify/require"
)

func TestResolveClaudePersonaOptInAndDeterministic(t *testing.T) {
	legacy := &Account{
		ID:       7,
		Platform: PlatformAnthropic,
		Type:     AccountTypeOAuth,
	}
	require.Nil(t, resolveClaudePersona(legacy))
	require.Equal(t, claude.EffectiveCLIVersion(), claudePersonaCLIVersion(legacy))

	acc := &Account{
		ID:       7,
		Platform: PlatformAnthropic,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			claudeFingerprintModeExtraKey: string(claudeFingerprintModePersona),
			claudeFingerprintSeedExtraKey: "claude-persona-seed-1",
		},
	}
	first := resolveClaudePersona(acc)
	require.NotNil(t, first)
	second := resolveClaudePersona(acc)
	require.NotNil(t, second)
	require.Equal(t, *first, *second)

	require.Contains(t, first.UserAgent, first.CLIVersion)
	require.Len(t, first.ClientID, 64)
	require.Equal(t, first.UserAgent, first.Headers()["User-Agent"])
	require.Equal(t, first.StainlessOS, first.Headers()["X-Stainless-OS"])
	require.Equal(t, first.StainlessArch, first.Headers()["X-Stainless-Arch"])
	require.Equal(t, first.StainlessPackageVersion, first.Headers()["X-Stainless-Package-Version"])
	require.Equal(t, first.StainlessRuntimeVersion, first.Headers()["X-Stainless-Runtime-Version"])
	require.Equal(t, first.CLIVersion, claudePersonaCLIVersion(acc))

	// Fallback seed (account ID) is also stable and account scoped.
	noSeed := &Account{
		ID:       8,
		Platform: PlatformAnthropic,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			claudeFingerprintModeExtraKey: string(claudeFingerprintModePersona),
		},
	}
	fallbackA := resolveClaudePersona(noSeed)
	fallbackB := resolveClaudePersona(noSeed)
	require.NotNil(t, fallbackA)
	require.Equal(t, *fallbackA, *fallbackB)

	// A seed alone is an implicit persona opt-in.
	seedOnly := &Account{
		ID:       9,
		Platform: PlatformAnthropic,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			claudeFingerprintSeedExtraKey: "claude-persona-seed-6",
		},
	}
	require.NotNil(t, resolveClaudePersona(seedOnly))
}

func TestClaudePersonaSystemPromptVersionCoherence(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-4-6","messages":[{"role":"user","content":[{"type":"text","text":"hello world"}]}]}`)
	version := "2.1.315"
	blocks, err := buildClaudeOAuthSystemPromptBlocksJSONWithVersion(body, "", "", version)
	require.NoError(t, err)
	require.NotEmpty(t, blocks)
	joined := string(blocks[0])
	require.True(t, strings.HasPrefix(joined, `{"text":"x-anthropic-billing-header: cc_version=`+version+"."))
	require.Contains(t, joined, "cc_entrypoint=cli")
}

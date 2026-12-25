package service

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
)

// Per-account Claude (Anthropic OAuth) egress persona.
//
// This is an experimental, opt-in implementation of "Option C": instead of
// exposing one global mimic identity to every subscription account, each
// account deterministically selects a coherent persona from a small catalogue
// of real-client-shaped profiles. The account opt-in is stored in
// extra["claude_fingerprint_mode"]="persona" (or presence of a seed).
const (
	claudeFingerprintModeExtraKey = "claude_fingerprint_mode"
	claudeFingerprintSeedExtraKey = "claude_fingerprint_seed"
)

type claudeFingerprintMode string

const (
	claudeFingerprintModeUnified claudeFingerprintMode = "unified"
	claudeFingerprintModePersona claudeFingerprintMode = "persona"
)

type claudePersonaTemplate struct {
	name                    string
	cliVersion              string
	stainlessPackageVersion string
	stainlessOS             string
	stainlessArch           string
	stainlessRuntimeVersion string
}

// Every entry must stay internally coherent: CLI version >= model gates,
// metadata format JSON (>= 2.1.78), recent beta list, and plausible
// OS/arch/Node/SDK combinations.
var claudePersonaCatalog = []claudePersonaTemplate{
	{name: "persona-v300-linux-x64", cliVersion: "2.1.300", stainlessPackageVersion: "0.128.0", stainlessOS: "Linux", stainlessArch: "x64", stainlessRuntimeVersion: "v26.3.0"},
	{name: "persona-v315-macos-arm64", cliVersion: "2.1.315", stainlessPackageVersion: "0.128.0", stainlessOS: "MacOS", stainlessArch: "arm64", stainlessRuntimeVersion: "v26.12.1"},
	{name: "persona-v321-linux-arm64", cliVersion: "2.1.321", stainlessPackageVersion: "0.128.0", stainlessOS: "Linux", stainlessArch: "arm64", stainlessRuntimeVersion: "v26.12.1"},
}

type claudePersona struct {
	Name                    string
	CLIVersion              string
	UserAgent               string
	StainlessLang           string
	StainlessPackageVersion string
	StainlessOS             string
	StainlessArch           string
	StainlessRuntime        string
	StainlessRuntimeVersion string
	ClientID                string
}

func (p *claudePersona) Headers() map[string]string {
	return map[string]string{
		"User-Agent":                                p.UserAgent,
		"X-Stainless-Lang":                          p.StainlessLang,
		"X-Stainless-Package-Version":               p.StainlessPackageVersion,
		"X-Stainless-OS":                            p.StainlessOS,
		"X-Stainless-Arch":                          p.StainlessArch,
		"X-Stainless-Runtime":                       p.StainlessRuntime,
		"X-Stainless-Runtime-Version":               p.StainlessRuntimeVersion,
		"X-Stainless-Retry-Count":                   "0",
		"X-Stainless-Timeout":                       "600",
		"X-App":                                     "cli",
		"Anthropic-Dangerous-Direct-Browser-Access": "true",
	}
}

func claudeFingerprintSeedFromExtra(extra map[string]any) string {
	if extra == nil {
		return ""
	}
	raw, _ := extra[claudeFingerprintSeedExtraKey].(string)
	return strings.TrimSpace(raw)
}

func claudeFingerprintModeFromExtra(extra map[string]any) claudeFingerprintMode {
	if extra == nil {
		return claudeFingerprintModeUnified
	}
	raw, _ := extra[claudeFingerprintModeExtraKey].(string)
	switch claudeFingerprintMode(strings.ToLower(strings.TrimSpace(raw))) {
	case claudeFingerprintModePersona:
		return claudeFingerprintModePersona
	case claudeFingerprintModeUnified:
		return claudeFingerprintModeUnified
	}
	// Presence of a seed is an implicit persona opt-in.
	if claudeFingerprintSeedFromExtra(extra) != "" {
		return claudeFingerprintModePersona
	}
	return claudeFingerprintModeUnified
}

// resolveClaudePersona returns the account's stable persona, or nil when the
// account uses the legacy unified identity.
func resolveClaudePersona(account *Account) *claudePersona {
	if account == nil || !account.IsAnthropicOAuthOrSetupToken() {
		return nil
	}
	if claudeFingerprintModeFromExtra(account.Extra) != claudeFingerprintModePersona {
		return nil
	}
	seed := claudeFingerprintSeedFromExtra(account.Extra)
	if seed == "" {
		// Stable fallback: account ID itself is a durable per-account seed.
		seed = fmt.Sprintf("sub2api:claude-account:%d", account.ID)
	}

	sum := sha256.Sum256([]byte("sub2api:claude-persona:v1:" + seed))
	idx := int(binary.BigEndian.Uint32(sum[:4]) % uint32(len(claudePersonaCatalog)))
	tpl := claudePersonaCatalog[idx]

	deviceHash := sha256.Sum256([]byte("sub2api:claude-device-id:v1:" + seed))
	return &claudePersona{
		Name:                    tpl.name,
		CLIVersion:              tpl.cliVersion,
		UserAgent:               "claude-cli/" + tpl.cliVersion + " (external, cli)",
		StainlessLang:           "js",
		StainlessPackageVersion: tpl.stainlessPackageVersion,
		StainlessOS:             tpl.stainlessOS,
		StainlessArch:           tpl.stainlessArch,
		StainlessRuntime:        "node",
		StainlessRuntimeVersion: tpl.stainlessRuntimeVersion,
		ClientID:                hex.EncodeToString(deviceHash[:]),
	}
}

func claudePersonaCLIVersion(account *Account) string {
	if p := resolveClaudePersona(account); p != nil {
		return p.CLIVersion
	}
	return claude.EffectiveCLIVersion()
}

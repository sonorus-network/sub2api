//go:build unit

package service

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/stretchr/testify/require"
)

func TestResolveTLSProfileDeterministicRandomSelection(t *testing.T) {
	svc := &TLSFingerprintProfileService{
		localCache: map[int64]*model.TLSFingerprintProfile{
			11: {ID: 11, Name: "profile-11"},
			22: {ID: 22, Name: "profile-22"},
		},
	}

	acc := &Account{
		ID:       1,
		Platform: PlatformAnthropic,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			"enable_tls_fingerprint":     true,
			"tls_fingerprint_profile_id": int64(-1),
		},
	}

	first := svc.ResolveTLSProfile(acc)
	second := svc.ResolveTLSProfile(acc)
	require.NotNil(t, first)
	require.NotNil(t, second)
	require.Equal(t, first.Name, second.Name)

	// Deterministic slot: accountID % len(sorted profile IDs).
	require.Equal(t, "profile-22", first.Name)

	acc2 := *acc
	acc2.ID = 2
	third := svc.ResolveTLSProfile(&acc2)
	require.NotNil(t, third)
	require.Equal(t, "profile-11", third.Name)
}

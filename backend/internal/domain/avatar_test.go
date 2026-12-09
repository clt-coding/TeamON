package domain

import "testing"

func TestAvatarURL(t *testing.T) {
	if got := AvatarURL("8b6f0d2e-0000-4000-8000-000000000001"); got != "/api/v1/avatars/8b6f0d2e-0000-4000-8000-000000000001" {
		t.Errorf("AvatarURL() = %q", got)
	}
}

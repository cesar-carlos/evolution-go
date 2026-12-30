package user_service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

func TestCommunityAvatar(t *testing.T) {
	denied, missing, limit := whatsmeow.ErrProfilePictureUnauthorized, whatsmeow.ErrProfilePictureNotSet, whatsmeow.ErrIQRateOverLimit
	for _, tc := range []struct {
		name, server    string
		first, second   error
		url             string
		want            error
		calls, cancelAt int
	}{
		{"community", types.GroupServer, denied, nil, "https://example.test/avatar", nil, 2, 0},
		{"private", types.GroupServer, denied, missing, "", denied, 2, 0},
		{"blank", types.GroupServer, denied, nil, " ", denied, 2, 0},
		{"rate limited", types.GroupServer, denied, limit, "", limit, 2, 0},
		{"cancel first", types.GroupServer, denied, nil, "", context.Canceled, 1, 1},
		{"cancel second", types.GroupServer, denied, nil, "url", context.Canceled, 2, 2},
		{"no photo", types.GroupServer, missing, nil, "", missing, 1, 0},
		{"user", types.DefaultUserServer, denied, nil, "", denied, 1, 0},
		{"lid", types.HiddenUserServer, denied, nil, "", denied, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, preview := range []bool{false, true} {
				ctx, cancel := context.WithTimeout(t.Context(), avatarRequestTimeout)
				jid := types.NewJID("123", tc.server)
				calls := 0
				client := avatarPictureFake{query: func(c context.Context, j types.JID, p *whatsmeow.GetProfilePictureParams) (*types.ProfilePictureInfo, error) {
					calls++
					if ctx != c || j != jid || p.Preview != preview || p.IsCommunity != (calls == 2) || p.ExistingID != "" {
						t.Fatal("changed query scope")
					}
					if tc.cancelAt == calls {
						cancel()
					}
					if calls == 1 {
						return nil, fmt.Errorf("picture: %w", tc.first)
					}
					return &types.ProfilePictureInfo{URL: tc.url}, tc.second
				}}
				got, err := queryAvatar(ctx, client, nil, jid, preview)
				cancel()
				if !errors.Is(err, tc.want) || calls != tc.calls || err == nil && (got == nil || got.URL != tc.url) || err != nil && got != nil {
					t.Fatalf("calls=%d err=%v", calls, err)
				}
			}
		})
	}
}

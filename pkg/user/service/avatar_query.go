package user_service

import (
	"context"
	"errors"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

type profilePictureClient interface {
	GetProfilePictureInfo(context.Context, types.JID, *whatsmeow.GetProfilePictureParams) (*types.ProfilePictureInfo, error)
}

// queryAvatar shares the caller's request budget across LID lookup and the IQ.
// Community parents share the group server but have a separate picture namespace.
func queryAvatar(ctx context.Context, client profilePictureClient, lids store.LIDStore, jid types.JID, preview bool) (*types.ProfilePictureInfo, error) {
	jid, err := resolveQueryJID(ctx, lids, jid)
	if err != nil {
		return nil, err
	}
	jid = jid.ToNonAD()
	pic, err := fetchProfilePicture(ctx, client, jid, preview)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if jid.Server == types.GroupServer && errors.Is(err, whatsmeow.ErrProfilePictureUnauthorized) {
		alt, altErr := client.GetProfilePictureInfo(ctx, jid, &whatsmeow.GetProfilePictureParams{Preview: preview, IsCommunity: true})
		switch {
		case ctx.Err() != nil:
			return nil, ctx.Err()
		case errors.Is(altErr, context.Canceled), errors.Is(altErr, context.DeadlineExceeded), errors.Is(altErr, whatsmeow.ErrIQRateOverLimit):
			return nil, altErr
		case altErr == nil && alt != nil && strings.TrimSpace(alt.URL) != "":
			return alt, nil
		default:
			return nil, err // A private group must still return 403.
		}
	}
	if err != nil {
		return nil, err
	}
	if pic == nil || strings.TrimSpace(pic.URL) == "" {
		return nil, whatsmeow.ErrProfilePictureNotSet
	}
	return pic, nil
}

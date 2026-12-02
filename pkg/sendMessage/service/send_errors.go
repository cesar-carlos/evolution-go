package send_service

import (
	"errors"
	"strings"

	instance_model "github.com/evolution-foundation/evolution-go/pkg/instance/model"
)

var (
	// ErrNumberNotRegistered is returned when WhatsApp reports the destination
	// is not a registered user. Handlers map it to HTTP 400; the JSON error
	// string is this sentinel's Error() text. Groups, broadcast, newsletter
	// and @lid skip the existence check.
	ErrNumberNotRegistered = errors.New("number is not registered on WhatsApp")
	// ErrNoActiveSession is returned when the instance has no paired WhatsApp
	// session (empty JID). Handlers map it to HTTP 409. Send must not start QR
	// or create a device; restore an already-paired session is still allowed.
	ErrNoActiveSession    = errors.New("no active WhatsApp session")
	errClientDisconnected = errors.New("client disconnected")
)

func hasPairedWhatsAppJID(instance *instance_model.Instance) bool {
	return instance != nil && strings.TrimSpace(instance.Jid) != ""
}

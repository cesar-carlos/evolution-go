package send_handler

import (
	"errors"
	"net/http"

	send_service "github.com/evolution-foundation/evolution-go/pkg/sendMessage/service"
	"github.com/gin-gonic/gin"
)

// writeSendError classifies send failures for POST /send/*.
// Unregistered destination → 400; unpaired instance (no JID) → 409 without starting QR.
// Remaining failures stay 500 with the existing error message.
func writeSendError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, send_service.ErrNumberNotRegistered):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": send_service.ErrNumberNotRegistered.Error()})
	case errors.Is(err, send_service.ErrNoActiveSession):
		ctx.JSON(http.StatusConflict, gin.H{"error": send_service.ErrNoActiveSession.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

package appserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"regexp"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/loggerlib"
)

const (
	RequestIdHeader = "X-Request-ID"
	requestIdBytes  = 8
)

// a caller-supplied id is kept only when it is short and plain
var validRequestId = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestIdMiddleware gives every request an id (the caller's X-Request-ID or a new one),
// returns it in the response header and puts it in the context so every log line has it.
func RequestIdMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestId := c.GetHeader(RequestIdHeader)
		if !validRequestId.MatchString(requestId) {
			requestId = newRequestId()
		}

		c.Header(RequestIdHeader, requestId)
		c.Set(string(loggerlib.RequestIdKey), requestId)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), loggerlib.RequestIdKey, requestId))

		c.Next()
	}
}

func newRequestId() string {
	b := make([]byte, requestIdBytes)
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}

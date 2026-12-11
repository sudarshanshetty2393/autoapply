package worker

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const wakeReadTimeout = 5 * time.Second

// serveWake listens for wake-up calls from the appserver (POST /wake), so people's own actions start a burst at once
// instead of waiting for the next one. It needs no database. token, when set, must match the X-Wake-Token header.
func serveWake(ctx context.Context, addr string, token string, wake chan<- struct{}) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /wake", func(w http.ResponseWriter, r *http.Request) {
		if token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Wake-Token")), []byte(token)) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		select {
		case wake <- struct{}{}:
		default: // a wake-up is already waiting
		}
		w.WriteHeader(http.StatusNoContent)
	})

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: wakeReadTimeout}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()

	logger.GetLogger().Infof("worker listening for wake-up calls on %s", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.GetLogger().Errorf("wake-up listener stopped: %v", err)
	}
}

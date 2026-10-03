package appserver

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

const (
	MsgTooManyRequests = "too many requests, slow down"
	healthPath         = "/health"
	sweepEvery         = time.Minute
)

// limiterSet keeps one token bucket per client and forgets idle clients.
type limiterSet struct {
	mu      sync.Mutex
	perMin  int
	burst   int
	idle    time.Duration
	clients map[string]*client
	swept   time.Time
}

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func newLimiterSet(perMinute int, burst int, idle time.Duration) *limiterSet {
	return &limiterSet{perMin: perMinute, burst: burst, idle: idle, clients: map[string]*client{}}
}

// allow takes a token for key; when empty it returns how long until the next one.
func (l *limiterSet) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.swept) > sweepEvery {
		for k, c := range l.clients {
			if now.Sub(c.lastSeen) > l.idle {
				delete(l.clients, k)
			}
		}
		l.swept = now
	}

	c, ok := l.clients[key]
	if !ok {
		c = &client{limiter: rate.NewLimiter(rate.Limit(float64(l.perMin)/time.Minute.Seconds()), l.burst)}
		l.clients[key] = c
	}
	c.lastSeen = now

	reservation := c.limiter.ReserveN(now, 1)
	if delay := reservation.DelayFrom(now); delay > 0 {
		reservation.CancelAt(now)
		return false, delay
	}

	return true, 0
}

// RateLimitByIP limits every route except /health per client IP (RATELIMIT_PERIPPERMINUTE).
func RateLimitByIP(cfg config.RateLimitConfig) gin.HandlerFunc {
	if !cfg.Enabled {
		return func(c *gin.Context) { c.Next() }
	}

	set := newLimiterSet(cfg.PerIPPerMinute, cfg.Burst, time.Duration(cfg.IdleMinutes)*time.Minute)

	return func(c *gin.Context) {
		if c.Request.URL.Path == healthPath {
			c.Next()
			return
		}
		limit(c, set, "ip:"+c.ClientIP())
	}
}

// RateLimitByUser limits logged-in routes per user (RATELIMIT_PERUSERPERMINUTE). Use after the auth middleware.
func RateLimitByUser(cfg config.RateLimitConfig) gin.HandlerFunc {
	if !cfg.Enabled {
		return func(c *gin.Context) { c.Next() }
	}

	set := newLimiterSet(cfg.PerUserPerMinute, cfg.Burst, time.Duration(cfg.IdleMinutes)*time.Minute)

	return func(c *gin.Context) {
		userId, err := common.ExtractUserIdFromCtx(c.Request.Context())
		if err != nil {
			c.Next()
			return
		}
		limit(c, set, "user:"+userId)
	}
}

func limit(c *gin.Context, set *limiterSet, key string) {
	ok, wait := set.allow(key, time.Now())
	if ok {
		c.Next()
		return
	}

	c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"code": httperror.TOO_MANY_REQUESTS, "message": MsgTooManyRequests, "errorCode": httperror.GetErrorCode(httperror.TOO_MANY_REQUESTS),
	})
}

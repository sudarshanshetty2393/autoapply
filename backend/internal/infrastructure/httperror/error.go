package httperror

type HTTPError struct {
	Code    int
	Message string
}

func (e *HTTPError) Error() string {
	return e.Message
}

func NewHTTPError(code int, message string) AppError {
	return &HTTPError{
		Code:    code,
		Message: message,
	}
}

const (
	BAD_REQUEST            = 400
	UNAUTHORIZED           = 401
	PAYMENT_REQUIRED       = 402 // the user's plan does not include this, or it is used up
	FORBIDDEN              = 403
	NOT_FOUND              = 404
	METHOD_NOT_ALLOWED     = 405
	NOT_ACCEPTABLE         = 406
	REQUEST_TIMEOUT        = 408
	CONFLICT               = 409
	GONE                   = 410
	PAYLOAD_TOO_LARGE      = 413
	UNSUPPORTED_MEDIA_TYPE = 415
	UNPROCESSABLE_ENTITY   = 422
	TOO_MANY_REQUESTS      = 429
	INTERNAL_SERVER_ERROR  = 500
	NOT_IMPLEMENTED        = 501
	BAD_GATEWAY            = 502
	SERVICE_UNAVAILABLE    = 503
	GATEWAY_TIMEOUT        = 504
)

var statusCodeMapper = map[int]string{
	BAD_REQUEST:            "BAD_REQUEST",
	UNAUTHORIZED:           "UNAUTHORIZED",
	PAYMENT_REQUIRED:       "PAYMENT_REQUIRED",
	FORBIDDEN:              "FORBIDDEN",
	NOT_FOUND:              "NOT_FOUND",
	METHOD_NOT_ALLOWED:     "METHOD_NOT_ALLOWED",
	NOT_ACCEPTABLE:         "NOT_ACCEPTABLE",
	REQUEST_TIMEOUT:        "REQUEST_TIMEOUT",
	CONFLICT:               "CONFLICT",
	GONE:                   "GONE",
	PAYLOAD_TOO_LARGE:      "PAYLOAD_TOO_LARGE",
	UNSUPPORTED_MEDIA_TYPE: "UNSUPPORTED_MEDIA_TYPE",
	UNPROCESSABLE_ENTITY:   "UNPROCESSABLE_ENTITY",
	TOO_MANY_REQUESTS:      "TOO_MANY_REQUESTS",
	INTERNAL_SERVER_ERROR:  "INTERNAL_SERVER_ERROR",
	NOT_IMPLEMENTED:        "NOT_IMPLEMENTED",
	BAD_GATEWAY:            "BAD_GATEWAY",
	SERVICE_UNAVAILABLE:    "SERVICE_UNAVAILABLE",
	GATEWAY_TIMEOUT:        "GATEWAY_TIMEOUT",
}

func GetErrorCode(code int) string {
	if status, exists := statusCodeMapper[code]; exists {
		return status
	}
	return "Unknown Status Code"
}

type AppError *HTTPError

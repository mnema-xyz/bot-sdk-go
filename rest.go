package mnema

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// BasePath is the path of the bot REST API.
const BasePath = "/api/bot/v1"

const (
	defaultMaxRetries = 3
	maxResponseBytes  = 16 << 20
)

// REST is the client of the bot REST API. It keeps within the server's rate
// limits (50 requests per second, 5 messages per 5 seconds per channel),
// waits out 429 answers (retry_after, Retry-After) with bounded retries, and
// stops waiting when the context ends. It is safe for concurrent use.
type REST struct {
	baseURL    string
	token      string
	http       *http.Client
	limits     *limiter
	maxRetries int
	logger     *slog.Logger
}

// NewREST returns a REST client for o.BaseURL and o.Token; the gateway fields
// of Options are ignored. New builds one for every Client.
func NewREST(o Options) (*REST, error) {
	base := strings.TrimRight(o.BaseURL, "/")
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("mnema: BaseURL must be an http or https URL, got %q", o.BaseURL)
	}
	if u.Scheme == "http" && !o.AllowInsecure && !isLoopbackHost(u.Hostname()) {
		return nil, fmt.Errorf("mnema: BaseURL %q is not https; set Options.AllowInsecure to send the token in clear text", o.BaseURL)
	}
	// An environment file often leaves a newline, and the server trims the
	// Authorization header the same way. IDENTIFY does not, so both copies
	// are the trimmed token. Only a character net/http will not send is an
	// error, and the error does not repeat the token.
	o.Token = strings.TrimSpace(o.Token)
	if o.Token == "" {
		return nil, errors.New("mnema: Token is required")
	}
	if tokenCannotBeSent(o.Token) {
		return nil, errors.New("mnema: Token contains a character that cannot be sent in an Authorization header")
	}
	hc := o.HTTPClient
	if hc == nil {
		// The bot API answers without redirects; one is answered as an error
		// rather than followed, so the token is sent to the configured
		// address only.
		hc = &http.Client{Timeout: 60 * time.Second, CheckRedirect: refuseRedirect}
	}
	retries := o.MaxRetries
	switch {
	case retries == 0:
		retries = defaultMaxRetries
	case retries < 0:
		retries = 0
	}
	return &REST{baseURL: base, token: o.Token, http: hc, limits: newLimiter(), maxRetries: retries, logger: loggerOr(o.Logger)}, nil
}

// tokenCannotBeSent reports whether s holds a byte net/http refuses in a
// header value: a control character other than tab, or DEL. Space, tab and
// non-ASCII can be sent; TrimSpace has already removed space around s.
func tokenCannotBeSent(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if (b < ' ' && b != '\t') || b == 0x7f {
			return true
		}
	}
	return false
}

// isLoopbackHost reports whether host is localhost or a loopback address.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".localhost") {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}

// refuseRedirect makes a client return a redirect answer instead of
// following it.
func refuseRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func loggerOr(l *slog.Logger) *slog.Logger {
	if l == nil {
		return slog.Default()
	}
	return l
}

// request is one call of the API. body is sent as is (it is kept for
// retries); out receives the decoded answer, unless the answer is empty.
type request struct {
	method      string
	path        string
	query       url.Values
	body        []byte
	contentType string
	out         any
}

func jsonRequest(method, path string, in, out any) (request, error) {
	req := request{method: method, path: path, out: out}
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return req, fmt.Errorf("mnema: encode request: %w", err)
		}
		req.body, req.contentType = b, "application/json"
	}
	return req, nil
}

// call sends a JSON request and decodes the answer into a new T; it returns
// nil without error when the server answered without a body (204).
func call[T any](ctx context.Context, r *REST, method, path string, in any) (*T, error) {
	out := new(T)
	req, err := jsonRequest(method, path, in, out)
	if err != nil {
		return nil, err
	}
	empty, err := r.do(ctx, req)
	if err != nil || empty {
		return nil, err
	}
	return out, nil
}

// do runs req, waiting for the rate limits and retrying 429 answers up to
// maxRetries times. It reports whether the answer had no body.
func (r *REST) do(ctx context.Context, req request) (bool, error) {
	key := bucketKey(req.method, req.path)
	for attempt := 0; ; attempt++ {
		if err := r.limits.acquire(ctx, key); err != nil {
			return false, err
		}
		status, header, body, err := r.send(ctx, req)
		if err != nil {
			return false, err
		}
		if status == http.StatusTooManyRequests {
			rl := parseRateLimit(header, body)
			// A wait beyond the cap is not taken or stored: the request fails
			// with the 429 and the bot decides, instead of every route
			// stalling behind one answer.
			if rl.RetryAfter > MaxRetryAfter {
				return false, rl
			}
			r.limits.pause(key, rl.Global, rl.RetryAfter+retryJitter())
			if attempt < r.maxRetries {
				r.logger.DebugContext(ctx, "mnema: rate limited, waiting", "bucket", key, "retry_after", rl.RetryAfter, "global", rl.Global)
				continue
			}
			return false, rl
		}
		return decodeAnswer(status, body, req.out)
	}
}

func (r *REST) send(ctx context.Context, req request) (int, http.Header, []byte, error) {
	u := r.baseURL + BasePath + req.path
	if len(req.query) > 0 {
		u += "?" + req.query.Encode()
	}
	var body io.Reader
	if req.body != nil {
		body = bytes.NewReader(req.body)
	}
	hr, err := http.NewRequestWithContext(ctx, req.method, u, body)
	if err != nil {
		return 0, nil, nil, fmt.Errorf("mnema: build request: %w", err)
	}
	hr.Header.Set("Authorization", "Bot "+r.token)
	hr.Header.Set("User-Agent", userAgent())
	hr.Header.Set("Accept", "application/json")
	if req.contentType != "" {
		hr.Header.Set("Content-Type", req.contentType)
	}
	res, err := r.http.Do(hr)
	if err != nil {
		return 0, nil, nil, r.requestError("", req, err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return 0, nil, nil, r.requestError("read answer of ", req, err)
	}
	return res.StatusCode, res.Header, b, nil
}

// requestError wraps a failed request's err with the method and the path,
// with an interaction or webhook token redacted there and in a *url.Error's
// URL.
func (r *REST) requestError(what string, req request, err error) error {
	path := redactPath(req.path)
	var ue *url.Error
	if errors.As(err, &ue) {
		ue.URL = r.baseURL + BasePath + path
	}
	return fmt.Errorf("mnema: %s%s %s: %w", what, req.method, path, err)
}

func decodeAnswer(status int, body []byte, out any) (bool, error) {
	if status < 200 || status > 299 {
		return false, parseError(status, body)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return true, nil
	}
	if out == nil {
		return false, nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return false, fmt.Errorf("mnema: decode answer: %w", err)
	}
	return false, nil
}

func parseError(status int, body []byte) *RESTError {
	var e struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	}
	if json.Unmarshal(body, &e) != nil || e.Message == "" {
		e.Message = strings.TrimSpace(string(body))
		if e.Message == "" {
			e.Message = http.StatusText(status)
		}
	}
	return &RESTError{Status: status, Code: e.Code, Message: e.Message}
}

// MaxRetryAfter is the longest 429 wait the client takes on its own.
const MaxRetryAfter = 60 * time.Second

// retryJitter spreads retries a little, so bots on one host do not return at once.
func retryJitter() time.Duration { return time.Duration(rand.Int64N(int64(250 * time.Millisecond))) }

// seconds turns a retry_after in seconds into a duration; anything that is not
// a positive finite number, or that does not fit, gives 0.
func seconds(s float64) time.Duration {
	if math.IsNaN(s) || s <= 0 {
		return 0
	}
	if s > float64(math.MaxInt64/int64(time.Second)) {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(s * float64(time.Second))
}

// retryAfterHeader reads a Retry-After value: delta-seconds, or an HTTP-date
// (RFC 9110). A date already in the past, or anything else, gives 0.
func retryAfterHeader(v string) time.Duration {
	if s, err := strconv.ParseFloat(v, 64); err == nil {
		return seconds(s)
	}
	at, err := http.ParseTime(v)
	if err != nil {
		return 0
	}
	if d := time.Until(at); d > 0 {
		return d
	}
	return 0
}

func parseRateLimit(h http.Header, body []byte) *RESTError {
	var rl struct {
		Message    string  `json:"message"`
		RetryAfter float64 `json:"retry_after"`
		Global     bool    `json:"global"`
	}
	_ = json.Unmarshal(body, &rl)
	wait := seconds(rl.RetryAfter)
	if wait <= 0 {
		wait = retryAfterHeader(h.Get("Retry-After"))
	}
	if wait <= 0 {
		wait = time.Second
	}
	if rl.Message == "" {
		rl.Message = "You are being rate limited."
	}
	global := rl.Global || h.Get("X-RateLimit-Global") == "true"
	return &RESTError{Status: http.StatusTooManyRequests, Message: rl.Message, RetryAfter: wait, Global: global}
}

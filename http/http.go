package http

import (
	"context"
	"encoding/json"
	"io"

	"log"
	"net/http"
	"strings"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/pkg"
)

type Client struct {
	URL string
}

// NewClient returns a new instance of Client.
func NewClient(u string) *Client {
	return &Client{URL: u}
}

func (c *Client) newRequest(
	ctx context.Context,
	method, url string,
	body io.Reader,
) (*http.Request, error) {
	// Build new request with base URL.
	req, err := http.NewRequest(method, c.URL+url, body)
	if err != nil {
		return nil, err
	}

	// Default to JSON format.
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-type", "application/json")

	return req, nil
}

type ErrorResponse struct {
	// Error string `json:"error"`
	Error string `json:"error"`
}

func parseResponseError(resp *http.Response) error {
	// defer resp.Body.Close()

	// Read the response body so we can reuse it for the error message if it
	// fails to decode as JSON.
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	// Parse JSON formatted error response.
	// If not JSON, use the response body as the error message.
	var errorResponse ErrorResponse
	if err := json.Unmarshal(buf, &errorResponse); err != nil {
		message := strings.TrimSpace(string(buf))
		if message == "" {
			message = "Empty response from server."
		}
		return pkg.Errorf(FromErrorStatusCode(resp.StatusCode), "server error: %s", message)
	}
	return pkg.Errorf(
		FromErrorStatusCode(resp.StatusCode),
		"server error: %s",
		errorResponse.Error,
	)
}

var codes = map[string]int{
	pkg.ECONFLICT:       http.StatusConflict,
	pkg.EINVALID:        http.StatusBadRequest,
	pkg.ENOTFOUND:       http.StatusNotFound,
	pkg.ENOTIMPLEMENTED: http.StatusNotImplemented,
	pkg.EUNAUTHORIZED:   http.StatusUnauthorized,
	pkg.EINTERNAL:       http.StatusInternalServerError,
}

func ErrorStatusCode(code string) int {
	if v, ok := codes[code]; ok {
		return v
	}
	return http.StatusInternalServerError
}

// FromErrorStatusCode returns the associated WTF code for an HTTP status code.
func FromErrorStatusCode(code int) string {
	for k, v := range codes {
		if v == code {
			return k
		}
	}
	return pkg.EINTERNAL
}
func LogError(r *http.Request, err error) {
	log.Printf("[http] error: %s %s: %s", r.Method, r.URL.Path, err)
}
func Error(w http.ResponseWriter, r *http.Request, err error) {
	code, message := pkg.ErrorCode(err), pkg.ErrorMessage(err)

	if code == pkg.EINTERNAL {
		pkg.ReportError(r.Context(), err, r)

		LogError(r, err)
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(ErrorStatusCode(code))
	json.NewEncoder(w).Encode(&ErrorResponse{Error: message})
}

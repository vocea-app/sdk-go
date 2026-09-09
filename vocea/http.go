package vocea

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

type httpClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func newHTTPClient(apiKey, baseURL string) *httpClient {
	return &httpClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func (c *httpClient) authHeader() string {
	return "Bearer " + c.apiKey
}

func (c *httpClient) do(ctx context.Context, method, path string, params url.Values, body io.Reader, contentType string) (*http.Response, error) {
	u := c.baseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.authHeader())
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return c.httpClient.Do(req)
}

func (c *httpClient) requestJSON(ctx context.Context, method, path string, params url.Values, reqBody, result any) error {
	var bodyReader io.Reader
	var ct string
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
		ct = "application/json"
	}
	resp, err := c.do(ctx, method, path, params, bodyReader, ct)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return c.decodeError(resp)
	}
	if result == nil || resp.StatusCode == 204 {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(result)
}

// multipartFile is one file attached to a multipart form.
type multipartFile struct {
	field    string
	filename string
	data     io.Reader
}

// requestMultipart posts a multipart form. Repeated values under the same key
// travel as repeated parts, which is how the API receives lists (providerIds)
// and several files under a single field (audio_sample).
func (c *httpClient) requestMultipart(ctx context.Context, path string, params, fields url.Values, files []multipartFile, result any) error {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, vs := range fields {
		for _, v := range vs {
			if err := mw.WriteField(k, v); err != nil {
				return err
			}
		}
	}
	for _, f := range files {
		if f.data == nil {
			continue
		}
		fw, err := mw.CreateFormFile(f.field, f.filename)
		if err != nil {
			return err
		}
		if _, err = io.Copy(fw, f.data); err != nil {
			return err
		}
	}
	if err := mw.Close(); err != nil {
		return err
	}
	resp, err := c.do(ctx, http.MethodPost, path, params, &buf, mw.FormDataContentType())
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return c.decodeError(resp)
	}
	if result == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(result)
}

func (c *httpClient) stream(ctx context.Context, path string) (io.ReadCloser, error) {
	resp, err := c.do(ctx, http.MethodGet, path, nil, nil, "")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, c.decodeError(resp)
	}
	return resp.Body, nil
}

func (c *httpClient) decodeError(resp *http.Response) error {
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if body == nil {
		// A body that is empty or not JSON leaves no hint: an empty map lets
		// APIError fall back to the text for the status instead of inventing
		// a "message" the API never sent.
		body = map[string]any{}
	}
	return &APIError{StatusCode: resp.StatusCode, Body: body}
}

// pathf builds a request path, escaping every argument.
//
// The ids come from the caller, and one carrying "/", "?" or "#" would
// silently change the route or turn the rest into a query string. Escaping
// here means no service has to remember to do it.
func pathf(format string, args ...string) string {
	escaped := make([]any, len(args))
	for i, a := range args {
		escaped[i] = url.PathEscape(a)
	}
	return fmt.Sprintf(format, escaped...)
}

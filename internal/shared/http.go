package shared

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/server"
	storecontext "github.com/MunifTanjim/stremthru/internal/store/context"
)

func IsMethod(r *http.Request, method string) bool {
	return r.Method == method
}

func GetQueryInt(queryParams url.Values, name string, defaultValue int) (int, error) {
	if qVal, ok := queryParams[name]; ok {
		v := qVal[0]
		if v == "" {
			return defaultValue, nil
		}

		val, err := strconv.Atoi(v)
		if err != nil {
			return 0, errors.New("invalid " + name)
		}
		return val, nil
	}
	return defaultValue, nil
}

func ReadRequestBodyJSON[T any](r *http.Request, payload T) error {
	contentType := r.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		return ErrorUnsupportedMediaType(r)
	}

	err := json.NewDecoder(r.Body).Decode(&payload)
	if err == nil {
		return err
	}
	if err == io.EOF {
		return ErrorBadRequest(r, "missing body")
	}
	error := core.NewAPIError("failed to decode body")
	error.Cause = err
	return error
}

type response struct {
	Data  any   `json:"data,omitempty"`
	Error error `json:"error,omitempty"`
}

func (res response) send(w http.ResponseWriter, r *http.Request, statusCode int) {
	if statusCode == http.StatusNoContent {
		w.WriteHeader(statusCode)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(res); err != nil {
		core.LogError(r, "failed to encode json", err)
	}
}

func SendError(w http.ResponseWriter, r *http.Request, err error) {
	var e core.StremThruError
	if sterr, ok := err.(core.StremThruError); ok {
		e = sterr
	} else if aerr, ok := err.(*server.APIError); ok {
		e = &core.Error{
			RequestId:  aerr.RequestId,
			Type:       core.ErrorTypeAPI,
			Code:       aerr.Code,
			Msg:        aerr.Message,
			Method:     aerr.Method,
			Path:       aerr.Path,
			StatusCode: aerr.StatusCode,
			Cause:      aerr.Cause,
		}
	} else {
		e = &core.Error{Cause: err}
	}
	e.Pack(r)
	e.PrepareResponse(w)

	ctx := server.GetReqCtx(r)
	ctx.Error = err

	res := &response{}
	res.Error = e.GetError()

	res.send(w, r, e.GetStatusCode())
}

func SendResponse(w http.ResponseWriter, r *http.Request, statusCode int, data any, err error) {
	if err != nil {
		SendError(w, r, err)
		return
	}

	res := &response{}
	res.Data = data

	res.send(w, r, statusCode)
}

func SendHTML(w http.ResponseWriter, statusCode int, data bytes.Buffer) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(statusCode)
	data.WriteTo(w)
}

func SendJSON(w http.ResponseWriter, r *http.Request, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(data); err != nil {
		core.LogError(r, "failed to encode json", err)
	}
}

func SendXML(w http.ResponseWriter, r *http.Request, statusCode int, v any) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(statusCode)
	encoder := xml.NewEncoder(w)
	encoder.Indent("", " ")
	w.Write([]byte(xml.Header))
	if err := encoder.Encode(v); err != nil {
		core.LogError(r, "failed to encode xml", err)
	}
}

var ipHeaderNames = []string{"x-client-ip", "x-forwarded-for", "cf-connecting-ip", "do-connecting-ip", "fastly-client-ip", "true-client-ip", "x-real-ip", "x-cluster-client-ip", "x-forwarded", "forwarded-for", "forwarded", "x-appengine-user-ip", "cf-pseudo-ipv4"}

// isIPHeader reports whether strings.ToLower(key) is one of ipHeaderNames.
func isIPHeader(key string) bool {
	for i := range len(key) {
		if key[i] >= utf8.RuneSelf {
			return slices.Contains(ipHeaderNames, strings.ToLower(key))
		}
	}
	for _, name := range ipHeaderNames {
		if len(name) == len(key) && strings.EqualFold(name, key) {
			return true
		}
	}
	return false
}

func copyHeaders(src http.Header, dest http.Header, stripIpHeaders bool) {
	for key, values := range src {
		if len(values) == 0 || (stripIpHeaders && isIPHeader(key)) {
			continue
		}
		// same as dest.Add for each value
		key = http.CanonicalHeaderKey(key)
		dest[key] = append(dest[key], values...)
	}
}

var proxyCopyBufferPool = sync.Pool{
	New: func() any {
		buf := make([]byte, 32*1024)
		return &buf
	},
}

var proxyHttpClientByTunnelType = map[config.TunnelType]*http.Client{
	config.TUNNEL_TYPE_NONE: func() *http.Client {
		transport := config.DefaultHTTPTransport.Clone()
		transport.Proxy = config.Tunnel.GetProxy(config.TUNNEL_TYPE_NONE)
		transport.ResponseHeaderTimeout = 90 * time.Second
		return &http.Client{
			Transport: transport,
		}
	}(),
	config.TUNNEL_TYPE_AUTO: func() *http.Client {
		transport := config.DefaultHTTPTransport.Clone()
		transport.Proxy = config.Tunnel.GetProxy(config.TUNNEL_TYPE_AUTO)
		transport.ResponseHeaderTimeout = 90 * time.Second
		return &http.Client{
			Transport: transport,
		}
	}(),
	config.TUNNEL_TYPE_FORCED: func() *http.Client {
		transport := config.DefaultHTTPTransport.Clone()
		transport.Proxy = config.Tunnel.GetProxy(config.TUNNEL_TYPE_FORCED)
		transport.ResponseHeaderTimeout = 90 * time.Second
		return &http.Client{
			Transport: transport,
		}
	}(),
}

func ProxyResponse(w http.ResponseWriter, r *http.Request, url string, tunnelType config.TunnelType) (bytesWritten int64, err error) {
	return ProxyResponseWithHeaders(w, r, url, tunnelType, nil)
}

// ProxyResponseWithHeaders copies the headers from r, without ip headers, to
// the upstream request. Each key in header then replaces any same-named
// header copied from r.
func ProxyResponseWithHeaders(w http.ResponseWriter, r *http.Request, url string, tunnelType config.TunnelType, header http.Header) (bytesWritten int64, err error) {
	proxyHttpClient, ok := proxyHttpClientByTunnelType[tunnelType]
	if !ok {
		SendError(w, r, ErrorBadRequest(r, "invalid tunnel type"))
		return
	}

	request, err := http.NewRequestWithContext(r.Context(), r.Method, url, nil)
	if err != nil {
		e := ErrorInternalServerError(r, "failed to create request")
		e.Cause = err
		SendError(w, r, e)
		return
	}

	copyHeaders(r.Header, request.Header, true)
	for key, values := range header {
		request.Header[http.CanonicalHeaderKey(key)] = values
	}

	response, err := proxyHttpClient.Do(request)
	if err != nil {
		e := ErrorBadGateway(r, "failed to request url")
		e.Cause = err
		SendError(w, r, e)
		return
	}
	defer response.Body.Close()

	copyHeaders(response.Header, w.Header(), false)

	w.WriteHeader(response.StatusCode)

	buf := proxyCopyBufferPool.Get().(*[]byte)
	defer proxyCopyBufferPool.Put(buf)

	return io.CopyBuffer(w, response.Body, *buf)
}

func extractRequestScheme(r *http.Request) string {
	scheme := r.Header.Get("X-Forwarded-Proto")

	if scheme == "" {
		scheme = r.URL.Scheme
	}

	if scheme == "" {
		scheme = "http"
		if r.TLS != nil {
			scheme = "https"
		}
	}

	return scheme
}

func extractRequestHost(r *http.Request) string {
	host := r.Header.Get("X-Forwarded-Host")

	if host == "" {
		host = r.Host
	}

	return host
}

func GetReversedHostname(r *http.Request) string {
	hostname := extractRequestHost(r)
	hostname, _, _ = strings.Cut(hostname, ":")
	if hostname == "localhost" || hostname == "127.0.0.1" {
		return "local.stremthru"
	}
	parts := strings.Split(hostname, ".")
	slices.Reverse(parts)
	return strings.Join(parts, ".")
}

func ExtractRequestBaseURL(r *http.Request) *url.URL {
	return &url.URL{
		Scheme: extractRequestScheme(r),
		Host:   extractRequestHost(r),
	}
}

func GetClientIP(r *http.Request, ctx *storecontext.Context) string {
	if !ctx.IsProxyAuthorized {
		return core.GetClientIP(r)
	}
	if ctx.Store != nil && config.StoreTunnel.GetTypeForAPI(string(ctx.Store.GetName())) == config.TUNNEL_TYPE_NONE {
		return config.IP.GetMachineIP()
	}
	return ""
}

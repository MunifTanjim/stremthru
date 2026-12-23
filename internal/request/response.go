package request

import (
	"io"
	"net/http"
)

type APIResponse[T any] struct {
	Header     http.Header
	StatusCode int
	Data       T
}

func NewAPIResponse[T any](res *http.Response, data T) APIResponse[T] {
	apiResponse := APIResponse[T]{
		StatusCode: 503,
		Data:       data,
	}
	if res != nil {
		apiResponse.Header = res.Header
		apiResponse.StatusCode = res.StatusCode
	}
	return apiResponse
}

type ResponseContainer interface {
	GetError(res *http.Response) error
	Unmarshal(res *http.Response, body []byte, v any) error
}

// largest initial buffer taken from Content-Length; the declared length is
// not trusted for more, the buffer grows past it as bytes arrive
const maxPresizedBodySize = 4 << 20 // 4 MiB

// ReadResponseBody reads res.Body like io.ReadAll, with the buffer pre-sized
// from a known Content-Length to skip the intermediate growth and final copy.
func ReadResponseBody(res *http.Response) ([]byte, error) {
	size := res.ContentLength
	if size <= 0 {
		return io.ReadAll(res.Body)
	}
	size = min(size, maxPresizedBodySize)

	// one extra byte lets the final read observe io.EOF without growing
	b := make([]byte, 0, size+1)
	for {
		n, err := res.Body.Read(b[len(b):cap(b)])
		b = b[:len(b)+n]
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			return b, err
		}
		if len(b) == cap(b) {
			b = append(b, 0)[:len(b)]
		}
	}
}

func ProcessResponseBody(res *http.Response, err error, v ResponseContainer) error {
	if err != nil {
		return err
	}

	if res.Request.Method == http.MethodHead {
		return nil
	}

	body, err := ReadResponseBody(res)
	defer res.Body.Close()

	if err != nil {
		return err
	}

	err = v.Unmarshal(res, body, v)
	if err != nil {
		return err
	}

	return v.GetError(res)
}

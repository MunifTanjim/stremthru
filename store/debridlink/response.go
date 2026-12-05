package debridlink

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/request"
)

type ResponseError struct {
	Err     ErrorCode `json:"error,omitempty"`
	ErrId   string    `json:"error_id,omitempty"`
	ErrDesc string    `json:"error_description,omitempty"`
}

func (e *ResponseError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

type ResponsePagination struct {
	Page     int `json:"page"`
	Pages    int `json:"pages"`
	Next     int `json:"next"`
	Previous int `json:"previous"`
}

type Response[T any] struct {
	*ResponseError
	Success bool `json:"success"`
	Value   T    `json:"value,omitempty"`
}

type PaginatedResponse[T any] struct {
	Response[[]T]
	Pagination ResponsePagination `json:"pagination"`
}

type ResponseEnvelop interface {
	IsSuccess() bool
	GetError() *ResponseError
}

func (r Response[any]) IsSuccess() bool {
	return r.Success
}

func (r Response[any]) GetError() *ResponseError {
	if r.IsSuccess() {
		return nil
	}
	return r.ResponseError
}

type APIResponse[T any] struct {
	Header     http.Header
	StatusCode int
	Data       T
}

func newAPIResponse[T any](res *http.Response, data T) APIResponse[T] {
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

func extractResponseError(statusCode int, body []byte, v ResponseEnvelop) error {
	if !v.IsSuccess() {
		return v.GetError()
	}
	if statusCode >= http.StatusBadRequest {
		return errors.New(string(body))
	}
	return nil
}

func processResponseBody(res *http.Response, err error, v ResponseEnvelop) error {
	if err != nil {
		return err
	}

	body, err := request.ReadResponseBody(res)
	defer res.Body.Close()

	if err != nil {
		return err
	}

	err = core.UnmarshalJSON(res.StatusCode, body, v)
	if err != nil {
		return err
	}

	return extractResponseError(res.StatusCode, body, v)
}

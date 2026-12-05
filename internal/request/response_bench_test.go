package request

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"testing"
)

type benchItem struct {
	Id       string   `json:"id"`
	Name     string   `json:"name"`
	Hash     string   `json:"hash"`
	Size     int64    `json:"size"`
	Status   string   `json:"status"`
	Progress int      `json:"progress"`
	Links    []string `json:"links"`
}

type benchResponse struct {
	Data []benchItem `json:"data"`
}

func (r *benchResponse) GetError(res *http.Response) error {
	if res.StatusCode >= http.StatusBadRequest {
		return errors.New(res.Status)
	}
	return nil
}

func (r *benchResponse) Unmarshal(res *http.Response, body []byte, v any) error {
	return json.Unmarshal(body, v)
}

func benchResponseBody(tb testing.TB) []byte {
	items := []benchItem{}
	for i := 0; len(items) < 1000; i++ {
		id := strconv.Itoa(1000000 + i)
		items = append(items, benchItem{
			Id:       id,
			Name:     "Some.Show.S01E" + strconv.Itoa(i%100) + ".2160p.WEB-DL.DDP5.1.H.265-GROUP.mkv",
			Hash:     "abcdef0123456789abcdef0123456789" + id[:7] + "0",
			Size:     int64(i) * 1048576,
			Status:   "downloaded",
			Progress: 100,
			Links:    []string{"https://example-debrid.com/d/" + id},
		})
		blob, err := json.Marshal(benchResponse{Data: items})
		if err != nil {
			tb.Fatal(err)
		}
		if len(blob) >= 100*1024 {
			return blob
		}
	}
	tb.Fatal("unreachable")
	return nil
}

func BenchmarkProcessResponseBody(b *testing.B) {
	body := benchResponseBody(b)
	req := &http.Request{Method: http.MethodGet}

	for _, bc := range []struct {
		name          string
		contentLength int64
	}{
		{"content_length", int64(len(body))},
		{"unknown_length", -1},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for b.Loop() {
				res := &http.Response{
					StatusCode:    http.StatusOK,
					Status:        "200 OK",
					ContentLength: bc.contentLength,
					Body:          io.NopCloser(bytes.NewReader(body)),
					Request:       req,
				}
				v := &benchResponse{}
				if err := ProcessResponseBody(res, nil, v); err != nil {
					b.Fatal(err)
				}
				if len(v.Data) == 0 {
					b.Fatal("empty data")
				}
			}
		})
	}
}

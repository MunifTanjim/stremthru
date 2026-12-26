package stremio_wrap

import (
	"context"
	"errors"
	"net/http"

	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/internal/shared"
	stremio_shared "github.com/MunifTanjim/stremthru/internal/stremio/shared"
)

type Ctx = stremio_shared.Ctx

var IsMethod = shared.IsMethod
var SendError = shared.SendError
var ExtractRequestBaseURL = shared.ExtractRequestBaseURL

var SendResponse = stremio_shared.SendResponse
var SendHTML = stremio_shared.SendHTML

// isClientGone reports whether err only comes from the client having gone
// away, so that nobody is left to answer.
func isClientGone(r *http.Request, err error) bool {
	return r.Context().Err() != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded))
}

// fetchErrorLevel is the level to log a failed upstream fetch at: debug when
// the fetch only failed because the client went away, error otherwise.
func fetchErrorLevel(r *http.Request, err error) logger.Level {
	if isClientGone(r, err) {
		return logger.LevelDebug
	}
	return logger.LevelError
}

func dedupeStreams(allStreams []WrappedStream) []WrappedStream {
	hashSeen := make(map[string]struct{}, len(allStreams))

	streams := make([]WrappedStream, 0, len(allStreams))
	for i := range allStreams {
		s := allStreams[i]
		if s.r != nil && s.r.Hash != "" {
			if _, seen := hashSeen[s.r.Hash]; seen {
				continue
			} else {
				hashSeen[s.r.Hash] = struct{}{}
			}
		}
		streams = append(streams, s)
	}
	return streams
}

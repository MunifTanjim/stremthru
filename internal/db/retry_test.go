package db

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
)

func TestRetryOnBusy(t *testing.T) {
	prevDelay := busyRetryDelay
	busyRetryDelay = time.Millisecond
	t.Cleanup(func() { busyRetryDelay = prevDelay })

	busy := sqlite3.Error{Code: sqlite3.ErrBusy}

	for _, tc := range []struct {
		name      string
		errs      []error
		wantErr   error
		wantCalls int
	}{
		{"no error", []error{nil}, nil, 1},
		{"busy then ok", []error{busy, nil}, nil, 2},
		{"wrapped busy then ok", []error{fmt.Errorf("touch: %w", busy), nil}, nil, 2},
		{"busy on every try", []error{busy, busy, busy, nil}, busy, 3},
		{"other error is not retried", []error{sqlite3.Error{Code: sqlite3.ErrConstraint}, nil}, sqlite3.Error{Code: sqlite3.ErrConstraint}, 1},
		{"plain error is not retried", []error{errors.New("x"), nil}, errors.New("x"), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := RetryOnBusy(func() error {
				err := tc.errs[calls]
				calls++
				return err
			})
			assert.Equal(t, tc.wantCalls, calls)
			if tc.wantErr == nil {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.wantErr.Error())
			}
		})
	}
}

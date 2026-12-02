package linqmcp

import (
	"errors"

	linq "github.com/teslashibe/linq-go"
	"github.com/teslashibe/mcptool"
)

// wrapErr converts a linq client error into a structured mcptool.Error using
// the SDK's stable Code values; unknown errors fall through.
func wrapErr(err error) error {
	if err == nil {
		return nil
	}
	var le *linq.Error
	if errors.As(err, &le) {
		return &mcptool.Error{Code: le.Code, Message: le.Message}
	}
	return err
}

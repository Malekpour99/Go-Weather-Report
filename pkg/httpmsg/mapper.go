package httpmsg

import (
	"net/http"

	"github.com/Malekpour99/Go-Weather-Report/pkg/errormsg"
	"github.com/Malekpour99/Go-Weather-Report/pkg/richerror"
)

// returning message and HTTP status code
func Error(err error) (message string, code int) {
	switch err := err.(type) {
	case richerror.RichError:
		msg := err.Message()

		// preventing exposure of unexpected error messages to clients
		code := mapKindToHTTPStatusCode(err.Kind())
		if code >= 500 {
			msg = errormsg.ErrorMsgSomethingWentWrong
		}

		return msg, code
	default:
		return err.Error(), http.StatusBadRequest
	}
}

// map custom kind codes to http response codes
func mapKindToHTTPStatusCode(kind richerror.Kind) int {
	switch kind {
	case richerror.KindInvalid:
		return http.StatusUnprocessableEntity
	case richerror.KindNotFound:
		return http.StatusNotFound
	case richerror.KindForbidden:
		return http.StatusForbidden
	case richerror.KindUnexpected:
		return http.StatusInternalServerError
	default:
		return http.StatusBadRequest
	}
}

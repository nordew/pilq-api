package apperr

import "net/http"

var kindToStatus = map[Kind]int{
	KindBadRequest:   http.StatusBadRequest,
	KindUnauthorized: http.StatusUnauthorized,
	KindForbidden:    http.StatusForbidden,
	KindNotFound:     http.StatusNotFound,
	KindConflict:        http.StatusConflict,
	KindTooManyRequests: http.StatusTooManyRequests,
	KindInternal:        http.StatusInternalServerError,
}

func HTTPStatus(err error) int {
	code, ok := kindToStatus[KindOf(err)]
	if !ok {
		return http.StatusInternalServerError
	}
	return code
}

func IsClient(err error) bool {
	kind := KindOf(err)
	return kind != KindInternal
}

package core_http_request

import (
	"fmt"
	"net/http"
	"strconv"

	core_errors "github.com/polinaiakovleva/checklist/internal/core/errors"
)

func GetIntPathValues(r *http.Request, key string) (int, error) {
	pathValue := r.PathValue(key)
	if pathValue == "" {
		return 0, fmt.Errorf("no key='%s' in path values: %w", core_errors.ErrInvalidArgument)
	}
	val, err := strconv.Atoi(pathValue)
	if err != nil {
		return 0, fmt.Errorf("path velue='%s' by key='%s' not a valid integer: %w", pathValue, key, err)
	}
	return val, nil
}

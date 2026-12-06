package users_transport_http

import (
	"net/http"

	"github.com/polinaiakovleva/checklist/internal/core/logger"
	core_http_request "github.com/polinaiakovleva/checklist/internal/core/transport/http/request"
	core_http_response "github.com/polinaiakovleva/checklist/internal/core/transport/http/response"
)

func (h *UsersHTTPHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userID, err := core_http_request.GetIntPathValues(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get user id path value",
		)
	}

	if err = h.usersService.DeleteUser(ctx, userID); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to delete user",
		)
	}

	responseHandler.NoContentResponse()
}

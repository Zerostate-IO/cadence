package system

import (
	"net/http"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/coreapi/response"
)

type Handler struct {
	Email string
}

func NewHandler() *Handler {
	return &Handler{
		Email: "opensource@subsonic.org",
	}
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	resp := response.NewSuccessResponse()
	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) GetLicense(w http.ResponseWriter, r *http.Request) {
	resp := response.LicenseResponse{
		BaseResponse: response.NewSuccessResponse(),
		License: &response.License{
			Email:          h.Email,
			Valid:          true,
			LicenseExpires: "2099-12-31T23:59:59",
			TrialExpires:   "2099-12-31T23:59:59",
		},
	}
	auth.WriteXMLResponse(w, r, resp)
}

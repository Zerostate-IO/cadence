package latemedia

import (
	"net/http"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/coreapi/response"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) GetPodcasts(w http.ResponseWriter, r *http.Request) {
	resp := response.PodcastsResponse{
		BaseResponse: response.NewSuccessResponse(),
		Podcasts:     &response.Podcasts{Channels: []response.PodcastChannel{}},
	}
	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) GetNewestPodcasts(w http.ResponseWriter, r *http.Request) {
	resp := response.NewestPodcastsResponse{
		BaseResponse:   response.NewSuccessResponse(),
		NewestPodcasts: &response.NewestPodcasts{Episodes: []response.PodcastEpisode{}},
	}
	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) RefreshPodcasts(w http.ResponseWriter, r *http.Request) {
	auth.WriteSuccessResponse(w, r)
}

func (h *Handler) CreatePodcastChannel(w http.ResponseWriter, r *http.Request) {
	auth.WriteSuccessResponse(w, r)
}

func (h *Handler) DeletePodcastChannel(w http.ResponseWriter, r *http.Request) {
	auth.WriteSuccessResponse(w, r)
}

func (h *Handler) DeletePodcastEpisode(w http.ResponseWriter, r *http.Request) {
	auth.WriteSuccessResponse(w, r)
}

func (h *Handler) DownloadPodcastEpisode(w http.ResponseWriter, r *http.Request) {
	auth.WriteSuccessResponse(w, r)
}

func (h *Handler) GetInternetRadioStations(w http.ResponseWriter, r *http.Request) {
	resp := response.InternetRadioStationsResponse{
		BaseResponse:          response.NewSuccessResponse(),
		InternetRadioStations: &response.InternetRadioStations{Stations: []response.InternetRadioStation{}},
	}
	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) GetLyrics(w http.ResponseWriter, r *http.Request) {
	resp := response.LyricsResponse{
		BaseResponse: response.NewSuccessResponse(),
		Lyrics:       &response.Lyrics{},
	}
	auth.WriteXMLResponse(w, r, resp)
}

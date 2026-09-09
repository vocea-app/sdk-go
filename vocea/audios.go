package vocea

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
)

// AudiosService handles TTS audio operations.
type AudiosService struct {
	http *httpClient
}

func (s *AudiosService) Generate(ctx context.Context, req GenerateAudioRequest) (*Audio, error) {
	var out Audio
	return &out, s.http.requestJSON(ctx, "POST", "/audios/generate", nil, req, &out)
}

func (s *AudiosService) List(ctx context.Context, page, limit int) (*PaginatedResponse[Audio], error) {
	p := url.Values{"page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(limit)}}
	var out PaginatedResponse[Audio]
	return &out, s.http.requestJSON(ctx, "GET", "/audios", p, nil, &out)
}

func (s *AudiosService) Get(ctx context.Context, id string) (*Audio, error) {
	var out Audio
	return &out, s.http.requestJSON(ctx, "GET", pathf("/audios/%s", id), nil, nil, &out)
}

func (s *AudiosService) Download(ctx context.Context, id string) (io.ReadCloser, error) {
	return s.http.stream(ctx, pathf("/audios/%s/download", id))
}

func (s *AudiosService) Delete(ctx context.Context, id string) error {
	return s.http.requestJSON(ctx, "DELETE", pathf("/audios/%s", id), nil, nil, nil)
}

// PlayURL returns the public playback URL for an audio.
//
// It needs no authentication, which is what makes it usable in an <audio> tag
// or shared with somebody who has no account. Use Download when you want the
// bytes instead.
func (s *AudiosService) PlayURL(id string) string {
	return fmt.Sprintf("%s/audios/%s/play.mp3", s.http.baseURL, url.PathEscape(id))
}

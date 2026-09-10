package vocea

import (
	"context"
	"io"
	"net/url"
	"strconv"
)

// SttService handles speech-to-text transcription.
type SttService struct {
	http *httpClient
}

// Transcribe converts audio to text.
//
// Leave language empty to let the provider detect it. Sending an empty
// "language" query parameter is not the same as omitting it, and it used to
// travel either way, so there was no way to ask for auto-detection.
func (s *SttService) Transcribe(ctx context.Context, audio io.Reader, filename, language string) (*TranscribeResult, error) {
	var out TranscribeResult
	var params url.Values
	if language != "" {
		params = url.Values{"language": {language}}
	}
	files := []multipartFile{{field: "audio", filename: filename, data: audio}}
	return &out, s.http.requestMultipart(ctx, "/stt/transcribe", params, nil, files, &out)
}

// ListTranscriptions returns the user's stored transcriptions, newest first.
func (s *SttService) ListTranscriptions(ctx context.Context, page, limit int) (*PaginatedResponse[Transcription], error) {
	p := url.Values{"page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(limit)}}
	var out PaginatedResponse[Transcription]
	return &out, s.http.requestJSON(ctx, "GET", "/stt/transcriptions", p, nil, &out)
}

// DeleteTranscription removes a stored transcription. The balance it consumed
// is not refunded.
func (s *SttService) DeleteTranscription(ctx context.Context, id string) error {
	return s.http.requestJSON(ctx, "DELETE", pathf("/stt/transcriptions/%s", id), nil, nil, nil)
}

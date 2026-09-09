package vocea

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strconv"
)

// VoicesService handles voice operations.
type VoicesService struct {
	http *httpClient
}

func (s *VoicesService) List(ctx context.Context, page, limit int) (*PaginatedResponse[Voice], error) {
	p := url.Values{"page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(limit)}}
	var out PaginatedResponse[Voice]
	return &out, s.http.requestJSON(ctx, "GET", "/voices", p, nil, &out)
}

// ListPublic browses the public catalogue. Pass a zero PublicVoiceFilters to
// list everything; empty fields are left out of the query.
func (s *VoicesService) ListPublic(ctx context.Context, page, limit int, filters PublicVoiceFilters) (*PaginatedResponse[Voice], error) {
	p := url.Values{"page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(limit)}}
	if filters.CountryID != "" {
		p.Set("countryId", filters.CountryID)
	}
	if filters.RegionID != "" {
		p.Set("regionId", filters.RegionID)
	}
	if filters.AgeRange != "" {
		p.Set("ageRange", filters.AgeRange)
	}
	var out PaginatedResponse[Voice]
	return &out, s.http.requestJSON(ctx, "GET", "/voices/public", p, nil, &out)
}

func (s *VoicesService) Get(ctx context.Context, id string) (*Voice, error) {
	var out Voice
	return &out, s.http.requestJSON(ctx, "GET", pathf("/voices/%s", id), nil, nil, &out)
}

// NamedReader is one audio sample: its contents plus the file name the API
// sees. The name matters because the API picks the decoder from its extension.
type NamedReader struct {
	Filename string
	R        io.Reader
}

// Clone creates a voice from one or more audio samples. The API accepts up to
// 20 files, all under the audio_sample field.
//
// providerIDs selects the providers the voice is cloned into. At least one is
// required: the API rejects an empty list with PROVIDERS_REQUIRED. Passing
// several clones the voice into every one of them.
func (s *VoicesService) Clone(ctx context.Context, name string, samples []NamedReader, providerIDs []string) (*Voice, error) {
	if len(samples) == 0 {
		return nil, errors.New("vocea: Clone requires at least one audio sample")
	}
	if len(providerIDs) == 0 {
		return nil, errors.New("vocea: Clone requires at least one provider ID")
	}
	fields := url.Values{"name": {name}}
	if len(providerIDs) > 0 {
		fields["providerIds"] = providerIDs
	}
	files := make([]multipartFile, 0, len(samples))
	for _, sample := range samples {
		files = append(files, multipartFile{field: "audio_sample", filename: sample.Filename, data: sample.R})
	}
	var out Voice
	return &out, s.http.requestMultipart(ctx, "/voices/clone", nil, fields, files, &out)
}

func (s *VoicesService) Update(ctx context.Context, id, name string) (*Voice, error) {
	var out Voice
	return &out, s.http.requestJSON(ctx, "PATCH", pathf("/voices/%s", id), nil, map[string]string{"name": name}, &out)
}

func (s *VoicesService) Delete(ctx context.Context, id string) error {
	return s.http.requestJSON(ctx, "DELETE", pathf("/voices/%s", id), nil, nil, nil)
}

func (s *VoicesService) Favorite(ctx context.Context, id string) (bool, error) {
	var out struct {
		IsFavorited bool `json:"isFavorited"`
	}
	return out.IsFavorited, s.http.requestJSON(ctx, "POST", pathf("/voices/%s/favorite", id), nil, nil, &out)
}

func (s *VoicesService) Sample(ctx context.Context, id string) (io.ReadCloser, error) {
	return s.http.stream(ctx, pathf("/voices/%s/sample", id))
}

// Earnings returns the monthly earnings history for a voice.
func (s *VoicesService) Earnings(ctx context.Context, id string) (*VoiceEarnings, error) {
	var out VoiceEarnings
	return &out, s.http.requestJSON(ctx, "GET", pathf("/voices/%s/earnings", id), nil, nil, &out)
}

// UpdateMetadata sets the origin and age range of a voice.
//
// The public catalogue requires all three filled in, so this is the step
// before RequestPublic. NewCountryName and NewRegionName create the entry when
// it does not exist yet instead of failing.
func (s *VoicesService) UpdateMetadata(ctx context.Context, id string, req UpdateVoiceMetadataRequest) (*Voice, error) {
	var out Voice
	return &out, s.http.requestJSON(ctx, "PATCH", pathf("/voices/%s/metadata", id), nil, req, &out)
}

// RequestPublic submits a voice to the public catalogue for review.
//
// It fails with VOICE_METADATA_INCOMPLETE if country, region or age range are
// missing: fill them in with UpdateMetadata first. Once published, the voice
// earns balance every time somebody else generates audio with it.
func (s *VoicesService) RequestPublic(ctx context.Context, id string) error {
	return s.http.requestJSON(ctx, "POST", pathf("/voices/%s/request-public", id), nil, nil, nil)
}

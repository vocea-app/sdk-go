package vocea

import "context"

// SpeechProvidersService son los proveedores de voz.
type SpeechProvidersService struct{ c *Client }

// List son los proveedores; sus IDs son los ProviderIDs de Voices.Clone.
func (s *SpeechProvidersService) List(ctx context.Context, opts ...RequestOption) ([]SpeechProvider, error) {
	return callList[SpeechProvider](ctx, s.c, speechProduct, "/providers", nil, "", opts)
}

// SpeechCountriesService son los países del catálogo de voces.
type SpeechCountriesService struct{ c *Client }

// List son los países.
func (s *SpeechCountriesService) List(ctx context.Context, opts ...RequestOption) ([]SpeechCountry, error) {
	return callList[SpeechCountry](ctx, s.c, speechProduct, "/countries", nil, "", opts)
}

// Regions son las regiones de un país (404 COUNTRY_NOT_FOUND si no existe).
func (s *SpeechCountriesService) Regions(ctx context.Context, countryID string, opts ...RequestOption) ([]SpeechRegion, error) {
	return callList[SpeechRegion](ctx, s.c, speechProduct, pathf("/countries/%s/regions", countryID), nil, "", opts)
}

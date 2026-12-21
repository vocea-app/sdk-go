package vocea

import "encoding/json"

// Los nombres de campo siguen el cable de Speech (camelCase), salvo los de
// SpeechVoiceProvider y las peticiones, que son snake_case en el cable.

// SpeechAudio es un audio generado. BalanceConsumed y BalanceAfter (números, en
// USD) solo vienen al generar.
type SpeechAudio struct {
	ID               string   `json:"id"`
	VoiceID          *string  `json:"voiceId"`
	ProviderVoiceID  *string  `json:"providerVoiceId"`
	TTSModelID       string   `json:"ttsModelId"`
	TextContent      string   `json:"textContent"`
	CharacterCount   int      `json:"characterCount"`
	LanguageCode     string   `json:"languageCode"`
	DurationSeconds  *float64 `json:"durationSeconds"`
	GenerationTimeMs *float64 `json:"generationTimeMs"`
	SpeakingRate     *float64 `json:"speakingRate"`
	Temperature      *float64 `json:"temperature"`
	Emotion          *string  `json:"emotion"`
	// AudioURL es la URL pública .../audios/{id}/play.mp3, sin credencial.
	AudioURL        string          `json:"audioUrl"`
	CreatedAt       string          `json:"createdAt"`
	BalanceConsumed *float64        `json:"balanceConsumed,omitempty"`
	BalanceAfter    *float64        `json:"balanceAfter,omitempty"`
	Raw             json.RawMessage `json:"-"`
}

// SpeechAudioPage es una página de audios.
type SpeechAudioPage struct {
	Items []SpeechAudio   `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
	Raw   json.RawMessage `json:"-"`
}

// SpeechTranscribeResult es el resultado de transcribir un audio.
type SpeechTranscribeResult struct {
	Transcript      string          `json:"transcript"`
	CharacterCount  int             `json:"characterCount"`
	BalanceConsumed float64         `json:"balanceConsumed"`
	DurationMs      *float64        `json:"durationMs"`
	Raw             json.RawMessage `json:"-"`
}

// SpeechTranscription es una transcripción guardada.
type SpeechTranscription struct {
	ID              string          `json:"id"`
	Transcript      string          `json:"transcript"`
	CharacterCount  int             `json:"characterCount"`
	BalanceConsumed float64         `json:"balanceConsumed"`
	LanguageCode    string          `json:"languageCode"`
	AudioSizeBytes  int64           `json:"audioSizeBytes"`
	DurationMs      *float64        `json:"durationMs"`
	CreatedAt       string          `json:"createdAt"`
	CreatedByUserID string          `json:"createdByUserId"`
	OrganizationID  string          `json:"organizationId"`
	Raw             json.RawMessage `json:"-"`
}

// SpeechTranscriptionPage es una página de transcripciones.
type SpeechTranscriptionPage struct {
	Items []SpeechTranscription `json:"items"`
	Total int                   `json:"total"`
	Page  int                   `json:"page"`
	Limit int                   `json:"limit"`
	Raw   json.RawMessage       `json:"-"`
}

// SpeechVoiceCountry es el país de una voz.
type SpeechVoiceCountry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

// SpeechVoiceRegion es la región de una voz.
type SpeechVoiceRegion struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SpeechVoiceWarning es un aviso al clonar (por proveedor).
type SpeechVoiceWarning struct {
	Provider string `json:"provider"`
	Text     string `json:"text"`
}

// SpeechVoiceProvider es el estado de una voz en un proveedor (snake_case en el
// cable).
type SpeechVoiceProvider struct {
	ProviderID       string  `json:"provider_id"`
	Name             string  `json:"name"`
	IsEnabled        bool    `json:"is_enabled"`
	IsCloned         bool    `json:"is_cloned"`
	LastUsedAt       *string `json:"last_used_at"`
	HasSamplePreview bool    `json:"has_sample_preview"`
}

// SpeechVoice es una voz de la organización. Warnings solo viene al clonar;
// IsFavorited y FavoritesCount, solo en algunas listas.
type SpeechVoice struct {
	ID                 string                `json:"id"`
	Name               string                `json:"name"`
	Status             string                `json:"status"`
	FailureReason      *string               `json:"failureReason"`
	CloneAudioDuration *float64              `json:"cloneAudioDuration"`
	LanguageCode       *string               `json:"languageCode"`
	CountryID          *string               `json:"countryId"`
	RegionID           *string               `json:"regionId"`
	AgeRange           *string               `json:"ageRange"`
	Gender             *string               `json:"gender"`
	Country            *SpeechVoiceCountry   `json:"country,omitempty"`
	Region             *SpeechVoiceRegion    `json:"region,omitempty"`
	IsPublicRequest    bool                  `json:"isPublicRequest"`
	IsPublic           bool                  `json:"isPublic"`
	PublicRejectReason *string               `json:"publicRejectReason"`
	TimesUsed          int                   `json:"timesUsed"`
	BalanceEarnedTotal float64               `json:"balanceEarnedTotal"`
	HasSamplePreview   bool                  `json:"hasSamplePreview"`
	LastUsedAt         *string               `json:"lastUsedAt"`
	CreatedAt          string                `json:"createdAt"`
	UpdatedAt          string                `json:"updatedAt"`
	DeletedAt          *string               `json:"deletedAt"`
	Providers          []SpeechVoiceProvider `json:"providers"`
	IsFavorited        *bool                 `json:"isFavorited,omitempty"`
	FavoritesCount     *int                  `json:"favoritesCount,omitempty"`
	Warnings           []SpeechVoiceWarning  `json:"warnings,omitempty"`
	Raw                json.RawMessage       `json:"-"`
}

// SpeechVoicePage es una página de voces.
type SpeechVoicePage struct {
	Items      []SpeechVoice   `json:"items"`
	Total      int             `json:"total"`
	Page       int             `json:"page"`
	Limit      int             `json:"limit"`
	TotalPages int             `json:"totalPages"`
	Raw        json.RawMessage `json:"-"`
}

// SpeechExploreVoice es una voz del explorador. Si Source es "provider", ID es
// el provider_voice_id que acepta Audios.Generate.
type SpeechExploreVoice struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	PreviewURL    *string         `json:"previewUrl"`
	Source        string          `json:"source"`
	ProviderName  *string         `json:"providerName"`
	ProviderLabel *string         `json:"providerLabel"`
	Gender        *string         `json:"gender"`
	LanguageCode  *string         `json:"languageCode"`
	Locale        *string         `json:"locale"`
	Tags          []string        `json:"tags"`
	AgeRange      *string         `json:"ageRange"`
	Accent        *string         `json:"accent"`
	UseCase       *string         `json:"useCase"`
	Description   *string         `json:"description"`
	Raw           json.RawMessage `json:"-"`
}

// SpeechExplorePage es una página del explorador de voces.
type SpeechExplorePage struct {
	Items []SpeechExploreVoice `json:"items"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Limit int                  `json:"limit"`
	Raw   json.RawMessage      `json:"-"`
}

// SpeechFavoriteResult es el resultado de alternar el favorito.
type SpeechFavoriteResult struct {
	IsFavorited bool            `json:"isFavorited"`
	Raw         json.RawMessage `json:"-"`
}

// SpeechTTSModelListItem es un modelo de la lista (con el precio de la
// organización si la petición lleva clave).
type SpeechTTSModelListItem struct {
	ID                 string          `json:"id"`
	Name               string          `json:"name"`
	Description        *string         `json:"description"`
	ProviderID         string          `json:"providerId"`
	MaxCharacters      int             `json:"maxCharacters"`
	IsActive           bool            `json:"isActive"`
	SortOrder          int             `json:"sortOrder"`
	CreatedAt          string          `json:"createdAt"`
	PricePerMillionUSD float64         `json:"pricePerMillionUsd"`
	Raw                json.RawMessage `json:"-"`
}

// SpeechTTSModel es el detalle de un modelo (no trae providerId ni
// maxCharacters).
type SpeechTTSModel struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	IsActive    bool            `json:"isActive"`
	SortOrder   int             `json:"sortOrder"`
	CreatedAt   string          `json:"createdAt"`
	Raw         json.RawMessage `json:"-"`
}

// SpeechLanguage es un idioma soportado.
type SpeechLanguage struct {
	Code string          `json:"code"`
	Name string          `json:"name"`
	Raw  json.RawMessage `json:"-"`
}

// SpeechTTSConfig dice qué modos de voz hay activos.
type SpeechTTSConfig struct {
	Full bool            `json:"full"`
	Lite bool            `json:"lite"`
	Raw  json.RawMessage `json:"-"`
}

// SpeechProvider es un proveedor de voz (inworld/Standard, minimax/Premium,
// elevenlabs/Studio...).
type SpeechProvider struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Label       string          `json:"label"`
	Description string          `json:"description"`
	Raw         json.RawMessage `json:"-"`
}

// SpeechCountry es un país del catálogo de voces.
type SpeechCountry struct {
	ID       string          `json:"id"`
	Code     string          `json:"code"`
	Name     string          `json:"name"`
	IsActive bool            `json:"isActive"`
	Raw      json.RawMessage `json:"-"`
}

// SpeechRegion es una región de un país.
type SpeechRegion struct {
	ID        string          `json:"id"`
	CountryID string          `json:"countryId"`
	Name      string          `json:"name"`
	IsActive  bool            `json:"isActive"`
	Raw       json.RawMessage `json:"-"`
}

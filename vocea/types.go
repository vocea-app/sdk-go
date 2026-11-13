package vocea

// Voice represents a cloned voice.
type Voice struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Status             string  `json:"status"` // pending | active | failed
	FailureReason      *string `json:"failureReason"`
	LangSet            *string `json:"langSet"`
	CountryID          *string `json:"countryId"`
	RegionID           *string `json:"regionId"`
	AgeRange           *string `json:"ageRange"`
	IsPublicRequest    bool    `json:"isPublicRequest"`
	IsPublic           bool    `json:"isPublic"`
	TimesUsed          int     `json:"timesUsed"`
	BalanceEarnedTotal float64 `json:"balanceEarnedTotal"`
	HasSamplePreview   bool    `json:"hasSamplePreview"`
	IsFavorited        bool    `json:"isFavorited"`
	FavoritesCount     int     `json:"favoritesCount"`
	CreatedAt          string  `json:"createdAt"`
	UpdatedAt          string  `json:"updatedAt"`
}

// TtsModel is a TTS model as returned by GET /tts-models/:id.
//
// The detail endpoint serves a reduced selection, so it carries neither
// ProviderID nor MaxCharacters. The listing does: see TtsModelListItem.
type TtsModel struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsActive    bool    `json:"isActive"`
	SortOrder   int     `json:"sortOrder"`
	CreatedAt   string  `json:"createdAt"`
}

// TtsModelListItem is a TTS model as returned by GET /tts-models, which adds
// two fields the detail endpoint omits.
//
// ProviderID matters more than it looks: it is the id VoicesService.Clone
// requires, and this listing is the only place the SDK can get it from.
type TtsModelListItem struct {
	TtsModel
	ProviderID string `json:"providerId"`
	// MaxCharacters is the per-generation limit for this model.
	MaxCharacters int `json:"maxCharacters"`
}

// TtsLanguage represents a supported language.
type TtsLanguage struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// TtsConfig reports which language sets are enabled.
type TtsConfig struct {
	Full bool `json:"full"`
	Lite bool `json:"lite"`
}

// Audio represents a generated TTS audio.
type Audio struct {
	ID              string  `json:"id"`
	VoiceID         string  `json:"voiceId"`
	TtsModelID      string  `json:"ttsModelId"`
	TextContent     string  `json:"textContent"`
	CharacterCount  int     `json:"characterCount"`
	LanguageCode    string  `json:"languageCode"`
	DurationSeconds float64 `json:"durationSeconds"`
	SpeakingRate    float64 `json:"speakingRate"`
	Temperature     float64 `json:"temperature"`
	Emotion         string  `json:"emotion"`
	AudioURL        string  `json:"audioUrl"`
	CreatedAt       string  `json:"createdAt"`
}

// TranscribeResult is the response from STT transcription.
type TranscribeResult struct {
	Transcript      string  `json:"transcript"`
	CharacterCount  int     `json:"characterCount"`
	BalanceConsumed float64 `json:"balanceConsumed"`
	DurationMs      int     `json:"durationMs"`
}

// UsdBalance is the user's available balance, in USD dollars.
type UsdBalance struct {
	Balance float64 `json:"balance"`
}

// BalancePackage is a top-up package on sale. PriceUsd is both what the user
// pays and the balance the purchase adds.
type BalancePackage struct {
	ID                    string  `json:"id"`
	Name                  string  `json:"name"`
	PriceUsd              float64 `json:"priceUsd"`
	IsActive              bool    `json:"isActive"`
	LemonsqueezyVariantID *string `json:"lemonsqueezyVariantId"`
	CreatedAt             string  `json:"createdAt"`
}

// Checkout is the response from POST /balance/checkout: the payment URL the
// user has to open to complete the purchase.
type Checkout struct {
	CheckoutURL string `json:"checkoutUrl"`
}

// TransactionType is the kind of movement a BalanceTransaction records.
type TransactionType string

const (
	// TransactionPurchase is balance bought through a package.
	TransactionPurchase TransactionType = "purchase"
	// TransactionConsumption is balance spent generating or transcribing audio.
	TransactionConsumption TransactionType = "consumption"
	// TransactionAdjustment is a manual correction made by the platform.
	TransactionAdjustment TransactionType = "adjustment"
	// TransactionEarnedPublicVoice is what the owner of a public voice earns
	// every time somebody else generates audio with it.
	TransactionEarnedPublicVoice TransactionType = "earned_public_voice"
	// TransactionWelcomeBonus is the starting balance granted on sign-up.
	TransactionWelcomeBonus TransactionType = "welcome_bonus"
)

// BalanceTransaction is one movement in the user's balance. Amount is in USD
// dollars: positive when it adds balance, negative when it spends it.
type BalanceTransaction struct {
	ID          string          `json:"id"`
	Type        TransactionType `json:"type"`
	Amount      float64         `json:"amount"`
	Description string          `json:"description"`
	CreatedAt   string          `json:"createdAt"`
}

// PaginatedResponse is a generic paginated list.
type PaginatedResponse[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
	// TotalPages is how many pages the API reports for the current Limit.
	TotalPages int `json:"totalPages"`
}

// GenerateAudioRequest is the body for POST /audios/generate.
type GenerateAudioRequest struct {
	// VoiceID is one of the user's cloned voices. Mutually exclusive with
	// ProviderVoiceID.
	VoiceID string `json:"voice_id,omitempty"`
	// ProviderVoiceID is a voice from the provider catalogue. Mutually
	// exclusive with VoiceID.
	ProviderVoiceID string `json:"provider_voice_id,omitempty"`
	Text            string `json:"text"`
	LanguageCode    string `json:"language_code"`
	// TtsModelID selects the TTS model/provider. Get IDs from ModelsService.List().
	TtsModelID *string `json:"tts_model_id,omitempty"`
	// Speed controls speaking rate (0.5–1.5). Default: 1.0. It applies to every
	// tier and goes outside AdvancedParams.
	Speed *float64 `json:"speed,omitempty"`
	// AdvancedParams carries the parameters of the voice's quality tier.
	// Sending one that belongs to another tier fails the request with
	// INVALID_ADVANCED_PARAMS, so build it with StandardParams, PremiumParams
	// or StudioParams rather than by hand.
	AdvancedParams map[string]any `json:"advanced_params,omitempty"`
	// VoiceSetting is kept for backwards compatibility. Prefer Speed and
	// AdvancedParams: the API maps this one onto them and ignores the rest.
	VoiceSetting *VoiceSetting `json:"voice_setting,omitempty"`
}

// Emotion is the tone Minimax interprets the text with.
type Emotion string

// The emotions the API accepts. Anything else is rejected.
const (
	EmotionNeutral   Emotion = "neutral"
	EmotionHappy     Emotion = "happy"
	EmotionSad       Emotion = "sad"
	EmotionAngry     Emotion = "angry"
	EmotionFearful   Emotion = "fearful"
	EmotionSurprised Emotion = "surprised"
	EmotionDisgusted Emotion = "disgusted"
	EmotionWhisper   Emotion = "whisper"
)

// StandardParams builds AdvancedParams for the standard tier (Inworld).
//
// expressiveness runs 0–100 and defaults to 50 when omitted. Low values read
// steadily and repeatably; high ones are more expressive but less predictable.
func StandardParams(expressiveness int) map[string]any {
	return map[string]any{"expressiveness": expressiveness}
}

// PremiumParams builds AdvancedParams for the premium tier (Minimax).
//
// pitch is the one parameter that is NOT a 0–100 scale: it is a whole number
// of semitones from -12 to 12, and 0 leaves the voice as it is. volume runs
// 0–100, defaulting to 50.
func PremiumParams(pitch, volume int, emotion Emotion) map[string]any {
	return map[string]any{"pitch": pitch, "volume": volume, "emotion": string(emotion)}
}

// StudioParams builds AdvancedParams for the studio tier (ElevenLabs).
//
// All three run 0–100. stability defaults to 50 (high sounds uniform across
// takes, low varies more), clarity to 75 (how closely the result sticks to the
// cloned voice) and style to 0 (raising it increases generation latency).
func StudioParams(stability, clarity, style int) map[string]any {
	return map[string]any{"stability": stability, "clarity": clarity, "style": style}
}

// VoiceSetting controls prosody for TTS generation (legacy).
type VoiceSetting struct {
	SpeakingRate *float64 `json:"speakingRate,omitempty"`
	Temperature  *float64 `json:"temperature,omitempty"`
	Emotion      *string  `json:"emotion,omitempty"`
}

// MonthlyEarning is one month of voice earnings.
type MonthlyEarning struct {
	Month         string  `json:"month"`
	BalanceEarned float64 `json:"balanceEarned"`
}

// VoiceEarnings is the response from GET /voices/:id/earnings.
type VoiceEarnings struct {
	Earnings           []MonthlyEarning `json:"earnings"`
	BalanceEarnedTotal float64          `json:"balanceEarnedTotal"`
	TimesUsed          int              `json:"timesUsed"`
}

// ─── Auth ───────────────────────────────────────────────────────────────────

// RegisterRequest is the body for POST /auth/register.
type RegisterRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	// BirthYear is required: the platform is not open to minors.
	BirthYear int `json:"birth_year"`
	// ReferralCode is the affiliate code of whoever invited the user.
	ReferralCode string `json:"referral_code,omitempty"`
	// AcceptTerms records that the person signing up has read and expressly
	// accepted Vocea's Terms of Service and Privacy Policy. Accepting is that
	// person's act: the SDK never sets it for you, and false (the zero value)
	// is not sent at all, so the body is identical to the one before this field
	// existed. Leave it unset while the API does not require it; once it does,
	// omitting it fails with an *APIError (400/422) carrying the server's
	// message.
	AcceptTerms bool `json:"accept_terms,omitempty"`
}

// LoginRequest is the body for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse carries the access token and the same sanitized profile that
// GET /users/me returns.
type LoginResponse struct {
	AccessToken string `json:"access_token"`
	User        User   `json:"user"`
}

// ─── Users ──────────────────────────────────────────────────────────────────

// User is the profile returned by GET /users/me, PATCH /users/me and the
// `user` field of a login response: the backend entity minus its secrets.
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	// FullName and PreferredLanguage come back in camelCase even though the
	// update request sends them in snake_case. They are different shapes.
	FullName string `json:"fullName"`
	// PreferredLanguage is a BCP-47 code. Always present: the column has a
	// default value.
	PreferredLanguage string `json:"preferredLanguage"`
	Role              string `json:"role"` // user | admin
	IsVerified        bool   `json:"isVerified"`
	// Balance is in USD dollars, with up to 8 decimal places.
	Balance   float64 `json:"balance"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// UpdateUserRequest is the body for PATCH /users/me. The keys are snake_case
// here and camelCase in the response; that asymmetry is the API's, not a bug.
type UpdateUserRequest struct {
	FullName          string `json:"full_name,omitempty"`
	PreferredLanguage string `json:"preferred_language,omitempty"`
}

// APIKeyStatus reports whether the account already has an API key issued.
type APIKeyStatus struct {
	HasAPIKey bool `json:"hasApiKey"`
}

// APIKeyCreated carries a freshly issued API key. It is shown once: the
// backend stores only a hash, so a lost key can only be replaced.
type APIKeyCreated struct {
	APIKey string `json:"apiKey"`
}

// ─── STT ────────────────────────────────────────────────────────────────────

// Transcription is one stored transcription, as listed by
// GET /stt/transcriptions.
type Transcription struct {
	ID             string `json:"id"`
	Transcript     string `json:"transcript"`
	CharacterCount int    `json:"characterCount"`
	DurationMs     int    `json:"durationMs"`
	CreatedAt      string `json:"createdAt"`
}

// ─── Voices ─────────────────────────────────────────────────────────────────

// UpdateVoiceMetadataRequest is the body for PATCH /voices/:id/metadata.
//
// A voice needs country, region and age range filled in before it can be
// submitted to the public catalogue. NewCountryName and NewRegionName create
// the entry when it does not exist yet, instead of failing.
type UpdateVoiceMetadataRequest struct {
	CountryID string `json:"countryId,omitempty"`
	RegionID  string `json:"regionId,omitempty"`
	// AgeRange is one of young, adult or senior.
	AgeRange       string `json:"ageRange,omitempty"`
	NewCountryName string `json:"newCountryName,omitempty"`
	NewRegionName  string `json:"newRegionName,omitempty"`
}

// PublicVoiceFilters narrows down the public catalogue. Zero values are
// omitted, so the zero struct lists everything.
type PublicVoiceFilters struct {
	CountryID string
	RegionID  string
	// AgeRange is one of young, adult or senior.
	AgeRange string
}

// ─── Referrals ──────────────────────────────────────────────────────────────

// Referral is one person the user brought in, with what they have generated.
type Referral struct {
	RefereeID    string `json:"refereeId"`
	RefereeEmail string `json:"refereeEmail"`
	RefereeName  string `json:"refereeName"`
	// TotalUsd is the commission this referee has generated, in USD.
	TotalUsd float64 `json:"totalUsd"`
	// LatestStatus is active or reversed, and is null while the referee has
	// not purchased anything yet.
	LatestStatus *string `json:"latestStatus"`
	LatestDate   string  `json:"latestDate"`
	HasPurchased bool    `json:"hasPurchased"`
}

// ReferralStats is the response from GET /balance/referrals.
type ReferralStats struct {
	Items []Referral `json:"items"`
	// TotalEarned is the sum of every active commission, in USD.
	TotalEarned float64 `json:"totalEarned"`
	// ReferralPercentage is the share of each top-up the referrer keeps.
	ReferralPercentage float64 `json:"referralPercentage"`
}

// ReferralCommission is one commission movement for a given referee.
type ReferralCommission struct {
	ID   string `json:"id"`
	Date string `json:"date"`
	// CommissionUsd is what the referrer earned from this purchase, in USD.
	CommissionUsd float64 `json:"commissionUsd"`
	// Status is active, or reversed when the purchase was refunded.
	Status  string  `json:"status"`
	OrderID *string `json:"orderId"`
}

// ReferralHistory is the response from GET /balance/referrals/:refereeId.
type ReferralHistory struct {
	RefereeID    string               `json:"refereeId"`
	RefereeEmail string               `json:"refereeEmail"`
	RefereeName  string               `json:"refereeName"`
	Transactions []ReferralCommission `json:"transactions"`
}

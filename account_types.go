package vocea

import "encoding/json"

// AccountMe es quien es la clave: la persona que la creó y la organización de
// la clave (con clave, Organizations trae solo esa).
type AccountMe struct {
	ID                   string                   `json:"id"`
	Email                string                   `json:"email"`
	FullName             string                   `json:"full_name"`
	Role                 string                   `json:"role"`
	PreferredLanguage    string                   `json:"preferred_language"`
	PreferredTheme       *string                  `json:"preferred_theme"`
	EmailVerified        bool                     `json:"email_verified"`
	Organizations        []AccountOrganizationRef `json:"organizations"`
	NeedsOrganization    bool                     `json:"needs_organization"`
	ActiveOrganizationID *string                  `json:"active_organization_id"`
	AffiliateCode        *string                  `json:"affiliate_code"`
	CreatedAt            string                   `json:"created_at"`
	Terms                AccountTerms             `json:"terms"`
	Raw                  json.RawMessage          `json:"-"`
}

// AccountOrganizationRef es una organización de la persona y su rol en ella.
type AccountOrganizationRef struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Role         string   `json:"role"`
	Entitlements []string `json:"entitlements"`
}

// AccountTerms es el estado de aceptación de los términos.
type AccountTerms struct {
	AcceptedVersion    *string `json:"accepted_version"`
	AcceptedAt         *string `json:"accepted_at"`
	CurrentVersion     string  `json:"current_version"`
	AcceptanceRequired bool    `json:"acceptance_required"`
}

// AccountWallet es la billetera de la organización. Los importes son cadenas
// decimales tal como las manda la API (AvailableUSD puede ser negativo).
type AccountWallet struct {
	OrganizationID string          `json:"organization_id"`
	AvailableUSD   string          `json:"available_usd"`
	HeldUSD        string          `json:"held_usd"`
	Currency       string          `json:"currency"`
	Status         string          `json:"status"`
	ActiveHolds    int             `json:"active_holds"`
	NextPollAt     *string         `json:"next_poll_at"`
	Raw            json.RawMessage `json:"-"`
}

// AccountTransactionPage es una página de movimientos.
type AccountTransactionPage struct {
	Items    []AccountTransaction `json:"items"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
	Total    int                  `json:"total"`
	Raw      json.RawMessage      `json:"-"`
}

// AccountTransaction es un movimiento de la billetera. AmountUSD lleva signo.
type AccountTransaction struct {
	ID                string          `json:"id"`
	Type              string          `json:"type"`
	AmountUSD         string          `json:"amount_usd"`
	BalanceAfterUSD   string          `json:"balance_after_usd"`
	Product           string          `json:"product"`
	DescriptionKey    string          `json:"description_key"`
	DescriptionParams map[string]any  `json:"description_params"`
	ReferenceType     *string         `json:"reference_type"`
	ReferenceID       *string         `json:"reference_id"`
	ActorType         string          `json:"actor_type"`
	ActorUserID       *string         `json:"actor_user_id"`
	ActorName         *string         `json:"actor_name"`
	WorkspaceID       *string         `json:"workspace_id"`
	WorkspaceName     *string         `json:"workspace_name"`
	CreatedAt         string          `json:"created_at"`
	Raw               json.RawMessage `json:"-"`
}

// AccountHold es una retención de saldo.
type AccountHold struct {
	ID            string          `json:"id"`
	Product       string          `json:"product"`
	AmountUSD     string          `json:"amount_usd"`
	Status        string          `json:"status"`
	ReferenceType *string         `json:"reference_type"`
	ExpiresAt     string          `json:"expires_at"`
	CreatedAt     string          `json:"created_at"`
	Raw           json.RawMessage `json:"-"`
}

// AccountWalletWorkspace es un espacio de trabajo con gasto en la billetera.
type AccountWalletWorkspace struct {
	Product     string          `json:"product"`
	WorkspaceID string          `json:"workspace_id"`
	Name        *string         `json:"name"`
	Raw         json.RawMessage `json:"-"`
}

// AccountPackage es un paquete de recarga.
type AccountPackage struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	PriceUSD string          `json:"price_usd"`
	Raw      json.RawMessage `json:"-"`
}

// AccountCheckout es la URL de pago que abre una persona. Crearlo no cobra.
type AccountCheckout struct {
	CheckoutID  string          `json:"checkout_id"`
	CheckoutURL string          `json:"checkout_url"`
	Raw         json.RawMessage `json:"-"`
}

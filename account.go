package vocea

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"sync"
)

// AccountService agrupa lo que una clave puede hacer en la cuenta. Con clave
// solo existen estas rutas (el resto, p. ej. claves, miembros o perfil, responde
// 403 api_key_not_allowed y el SDK no lo ofrece).
type AccountService struct {
	Wallet  *AccountWalletService
	Billing *AccountBillingService

	c     *Client
	mu    sync.Mutex
	orgID string
}

// AccountWalletService es la billetera de la organización (account:wallet.read).
type AccountWalletService struct{ s *AccountService }

// AccountBillingService son los paquetes y el pago.
type AccountBillingService struct{ s *AccountService }

func newAccountService(c *Client) *AccountService {
	s := &AccountService{c: c}
	s.Wallet = &AccountWalletService{s: s}
	s.Billing = &AccountBillingService{s: s}
	return s
}

// Me es quien es la clave (GET /me). Sirve cualquier ámbito.
func (s *AccountService) Me(ctx context.Context, opts ...RequestOption) (*AccountMe, error) {
	var out AccountMe
	if err := s.c.callJSON(ctx, "account", http.MethodGet, "/me", nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// OrganizationID es la organización de la clave (active_organization_id de
// GET /me). Se guarda tras la primera lectura correcta: una clave nunca cambia
// de organización.
func (s *AccountService) OrganizationID(ctx context.Context, opts ...RequestOption) (string, error) {
	s.mu.Lock()
	id := s.orgID
	s.mu.Unlock()
	if id != "" {
		return id, nil
	}
	me, err := s.Me(ctx, opts...)
	if err != nil {
		return "", err
	}
	if me.ActiveOrganizationID == nil || *me.ActiveOrganizationID == "" {
		return "", argErr("la clave no devolvió active_organization_id")
	}
	s.mu.Lock()
	s.orgID = *me.ActiveOrganizationID
	s.mu.Unlock()
	return *me.ActiveOrganizationID, nil
}

// org usa la organización dada o, si viene vacía, la de la clave.
func (s *AccountService) org(ctx context.Context, id string, opts []RequestOption) (string, error) {
	if id != "" {
		return id, nil
	}
	return s.OrganizationID(ctx, opts...)
}

// AccountWalletGetParams: OrganizationID vacío usa la de la clave.
type AccountWalletGetParams struct {
	OrganizationID string
}

// Get es el saldo de la organización (GET /organizations/{id}/wallet).
func (w *AccountWalletService) Get(ctx context.Context, p AccountWalletGetParams, opts ...RequestOption) (*AccountWallet, error) {
	org, err := w.s.org(ctx, p.OrganizationID, opts)
	if err != nil {
		return nil, err
	}
	var out AccountWallet
	if err := w.s.c.callJSON(ctx, "account", http.MethodGet, pathf("/organizations/%s/wallet", org), nil, nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// AccountWalletListTransactionsParams: cero = no se envía. PageSize va de 1 a
// 100 (20 en el servidor). Type, Product y WorkspaceID filtran; los valores
// inválidos los rechaza la API con 422.
type AccountWalletListTransactionsParams struct {
	OrganizationID string
	Page           int
	PageSize       int
	Type           string
	Product        string
	WorkspaceID    string
}

func (p AccountWalletListTransactionsParams) query() url.Values {
	q := url.Values{}
	setInt(q, "page", p.Page)
	setInt(q, "page_size", p.PageSize)
	setStr(q, "type", p.Type)
	setStr(q, "product", p.Product)
	setStr(q, "workspace_id", p.WorkspaceID)
	return q
}

// ListTransactions es una página de movimientos (más recientes primero).
func (w *AccountWalletService) ListTransactions(ctx context.Context, p AccountWalletListTransactionsParams, opts ...RequestOption) (*AccountTransactionPage, error) {
	org, err := w.s.org(ctx, p.OrganizationID, opts)
	if err != nil {
		return nil, err
	}
	var out AccountTransactionPage
	if err := w.s.c.callJSON(ctx, "account", http.MethodGet, pathf("/organizations/%s/wallet/transactions", org), p.query(), nil, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListTransactionsAll recorre todas las páginas. Usa PageSize 100 si no se da.
func (w *AccountWalletService) ListTransactionsAll(ctx context.Context, p AccountWalletListTransactionsParams, opts ...RequestOption) *Iter[AccountTransaction] {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = 100
	}
	return newIter(ctx, func(ctx context.Context) ([]AccountTransaction, bool, error) {
		page, err := w.ListTransactions(ctx, p, opts...)
		if err != nil {
			return nil, false, err
		}
		more := len(page.Items) > 0 && page.Page*page.PageSize < page.Total
		p.Page++
		return page.Items, more, nil
	})
}

// AccountWalletListHoldsParams: Status es active (por omisión del servidor),
// settled, released o expired.
type AccountWalletListHoldsParams struct {
	OrganizationID string
	Status         string
}

// ListHolds son las retenciones de saldo (de "items").
func (w *AccountWalletService) ListHolds(ctx context.Context, p AccountWalletListHoldsParams, opts ...RequestOption) ([]AccountHold, error) {
	org, err := w.s.org(ctx, p.OrganizationID, opts)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	setStr(q, "status", p.Status)
	return callList[AccountHold](ctx, w.s.c, "account", pathf("/organizations/%s/wallet/holds", org), q, "items", opts)
}

// AccountWalletListWorkspacesParams: OrganizationID vacío usa la de la clave.
type AccountWalletListWorkspacesParams struct {
	OrganizationID string
}

// ListWorkspaces son los espacios de trabajo con gasto (de "items").
func (w *AccountWalletService) ListWorkspaces(ctx context.Context, p AccountWalletListWorkspacesParams, opts ...RequestOption) ([]AccountWalletWorkspace, error) {
	org, err := w.s.org(ctx, p.OrganizationID, opts)
	if err != nil {
		return nil, err
	}
	return callList[AccountWalletWorkspace](ctx, w.s.c, "account", pathf("/organizations/%s/wallet/workspaces", org), nil, "items", opts)
}

// ListPackages son los paquetes de recarga (GET /billing/packages, pública; de
// "items").
func (b *AccountBillingService) ListPackages(ctx context.Context, opts ...RequestOption) ([]AccountPackage, error) {
	return callList[AccountPackage](ctx, b.s.c, "account", "/billing/packages", nil, "items", opts)
}

// AccountBillingCreateCheckoutParams: SuccessURL debe tener un origen permitido
// por la cuenta (si no, 422 success_url_not_allowed); vacía, la cuenta vuelve a
// su página de billetera.
type AccountBillingCreateCheckoutParams struct {
	PackageID      string
	SuccessURL     string
	OrganizationID string
}

// CreateCheckout crea el pago de un paquete (account:billing.write; quien creó
// la clave debe ser owner). No cobra: devuelve la URL de pago que abre una
// persona.
func (b *AccountBillingService) CreateCheckout(ctx context.Context, p AccountBillingCreateCheckoutParams, opts ...RequestOption) (*AccountCheckout, error) {
	org, err := b.s.org(ctx, p.OrganizationID, opts)
	if err != nil {
		return nil, err
	}
	body := struct {
		PackageID  string `json:"package_id"`
		SuccessURL string `json:"success_url,omitempty"`
	}{p.PackageID, p.SuccessURL}
	var out AccountCheckout
	if err := b.s.c.callJSON(ctx, "account", http.MethodPost, pathf("/organizations/%s/billing/checkout", org), nil, body, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- ayudas de query

func setStr(q url.Values, k, v string) {
	if v != "" {
		q.Set(k, v)
	}
}

func setInt(q url.Values, k string, v int) {
	if v != 0 {
		q.Set(k, strconv.Itoa(v))
	}
}

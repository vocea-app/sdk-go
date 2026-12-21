package vocea

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// itemsJSON: n elementos {"id":"<prefijo><i>"} a partir de from.
func itemsJSON(prefix string, from, n int) string {
	var xs []string
	for i := from; i < from+n; i++ {
		xs = append(xs, fmt.Sprintf(`{"id":"%s%d"}`, prefix, i))
	}
	return "[" + strings.Join(xs, ",") + "]"
}

func TestIterPageLimitSpeech(t *testing.T) {
	// 5 audios, limit 2: páginas de 2, 2 y 1.
	f := newFake(t)
	f.on("GET "+speechBase+"/audios", func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		n := 2
		if page == 3 {
			n = 1
		}
		fmt.Fprintf(w, `{"items":%s,"total":5,"page":%d,"limit":%d}`, itemsJSON("a", (page-1)*limit, n), page, limit)
	})
	c := newTestClient(t, f)
	it := c.Speech.Audios.ListAll(bg(), SpeechAudiosListParams{Limit: 2})
	var ids []string
	for it.Next() {
		ids = append(ids, it.Current().ID)
		if len(it.Current().Raw) == 0 {
			t.Fatal("el elemento no trae Raw")
		}
	}
	mustNoErr(t, it.Err())
	if strings.Join(ids, ",") != "a0,a1,a2,a3,a4" {
		t.Fatalf("ids = %v", ids)
	}
	rs := f.requests()
	if len(rs) != 3 || rs[0].Query("page") != "1" || rs[2].Query("page") != "3" || rs[1].Query("limit") != "2" {
		t.Fatalf("peticiones = %d", len(rs))
	}
}

func TestIterDefaultsToMaxLimitAndStopsOnEmpty(t *testing.T) {
	f := newFake(t)
	f.on("GET "+speechBase+"/voices", func(w http.ResponseWriter, r *http.Request) {
		// total declarado mayor que lo que hay: la página vacía corta.
		if r.URL.Query().Get("page") == "1" {
			fmt.Fprintf(w, `{"items":%s,"total":500,"page":1,"limit":100}`, itemsJSON("v", 0, 3))
			return
		}
		fmt.Fprint(w, `{"items":[],"total":500,"page":2,"limit":100}`)
	})
	c := newTestClient(t, f)
	it := c.Speech.Voices.ListAll(bg(), SpeechVoicesListParams{})
	n := 0
	for it.Next() {
		n++
	}
	mustNoErr(t, it.Err())
	if n != 3 {
		t.Fatalf("n = %d", n)
	}
	if rs := f.requests(); rs[0].Query("limit") != "100" || len(rs) != 2 {
		t.Fatalf("limit=%q peticiones=%d", rs[0].Query("limit"), len(rs))
	}
}

func TestIterEmptyFirstPage(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+speechBase+"/stt/transcriptions", 200, `{"items":[],"total":0,"page":1,"limit":100}`)
	c := newTestClient(t, f)
	it := c.Speech.Stt.ListTranscriptionsAll(bg(), SpeechSttListTranscriptionsParams{})
	if it.Next() || it.Err() != nil || len(f.requests()) != 1 {
		t.Fatalf("err=%v peticiones=%d", it.Err(), len(f.requests()))
	}
	if it.Next() {
		t.Fatal("Next después del final")
	}
}

func TestIterPageSizeAccount(t *testing.T) {
	f := newFake(t)
	f.reply("GET "+accountBase+"/me", 200, `{"active_organization_id":"o1"}`)
	f.on("GET "+accountBase+"/organizations/o1/wallet/transactions", func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
		n := size
		if page == 3 {
			n = 1
		}
		fmt.Fprintf(w, `{"items":%s,"page":%d,"page_size":%d,"total":7}`, itemsJSON("t", (page-1)*size, n), page, size)
	})
	c := newTestClient(t, f)
	it := c.Account.Wallet.ListTransactionsAll(bg(), AccountWalletListTransactionsParams{PageSize: 3, Type: "consumption"})
	var n int
	for it.Next() {
		n++
	}
	mustNoErr(t, it.Err())
	if n != 7 {
		t.Fatalf("n = %d", n)
	}
	var tx []recorded
	for _, r := range f.requests() {
		if strings.HasSuffix(r.Path, "/transactions") {
			tx = append(tx, r)
		}
	}
	if len(tx) != 3 || tx[0].Query("type") != "consumption" || tx[2].Query("page") != "3" || tx[0].Query("page_size") != "3" {
		t.Fatalf("peticiones = %+v", tx)
	}
}

func TestIterLimitOffsetCalls(t *testing.T) {
	f := newFake(t)
	f.on("GET "+callsBase+"/workspaces/ws1/calls", func(w http.ResponseWriter, r *http.Request) {
		off, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		lim, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		n := min(lim, 7-off)
		fmt.Fprintf(w, `{"calls":%s,"total":7,"limit":%d,"offset":%d}`, itemsJSON("c", off, n), lim, off)
	})
	c := newTestClient(t, f)
	it := c.Calls.Calls.ListAll(bg(), "ws1", CallsCallsListParams{Limit: 3})
	var ids []string
	for it.Next() {
		ids = append(ids, it.Current().ID)
	}
	mustNoErr(t, it.Err())
	if strings.Join(ids, ",") != "c0,c1,c2,c3,c4,c5,c6" {
		t.Fatalf("ids = %v", ids)
	}
	rs := f.requests()
	if len(rs) != 3 || rs[1].Query("offset") != "3" || rs[2].Query("offset") != "6" {
		t.Fatalf("peticiones = %d", len(rs))
	}
}

func TestIterCursor(t *testing.T) {
	f := newFake(t)
	f.on("GET "+callsBase+"/workspaces/ws1/campaigns", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("cursor") {
		case "":
			fmt.Fprintf(w, `{"campaigns":%s,"next_cursor":"p2"}`, itemsJSON("k", 0, 2))
		case "p2":
			fmt.Fprintf(w, `{"campaigns":%s,"next_cursor":"p3"}`, itemsJSON("k", 2, 2))
		case "p3":
			fmt.Fprintf(w, `{"campaigns":%s,"next_cursor":null}`, itemsJSON("k", 4, 1))
		}
	})
	c := newTestClient(t, f)
	it := c.Calls.Campaigns.ListAll(bg(), "ws1", CallsCampaignsListParams{Status: "running"})
	var ids []string
	for it.Next() {
		ids = append(ids, it.Current().ID)
	}
	mustNoErr(t, it.Err())
	if strings.Join(ids, ",") != "k0,k1,k2,k3,k4" {
		t.Fatalf("ids = %v", ids)
	}
	rs := f.requests()
	if len(rs) != 3 || rs[0].Query("status") != "running" || rs[2].Query("status") != "running" || rs[0].Query("limit") != "200" || rs[2].Query("cursor") != "p3" {
		t.Fatalf("peticiones = %+v", rs)
	}
}

func TestIterCursorOtherListings(t *testing.T) {
	// Pedidos, rellamadas y notas siguen el mismo modelo.
	f := newFake(t)
	page := func(key, prefix string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("cursor") == "" {
				fmt.Fprintf(w, `{"%s":%s,"next_cursor":"x"}`, key, itemsJSON(prefix, 0, 2))
				return
			}
			fmt.Fprintf(w, `{"%s":%s,"next_cursor":null}`, key, itemsJSON(prefix, 2, 1))
		}
	}
	f.on("GET "+callsBase+"/workspaces/ws1/campaigns/k1/orders", page("orders", "o"))
	f.on("GET "+callsBase+"/workspaces/ws1/callbacks", page("items", "b"))
	f.on("GET "+callsBase+"/workspaces/ws1/notes", page("items", "n"))
	c := newTestClient(t, f)
	count := func(next func() bool) int {
		n := 0
		for next() {
			n++
		}
		return n
	}
	o := c.Calls.Orders.ListAll(bg(), "ws1", "k1", CallsOrdersListParams{})
	b := c.Calls.Callbacks.ListAll(bg(), "ws1", CallsCallbacksListParams{})
	n := c.Calls.Notes.ListAll(bg(), "ws1", CallsNotesListParams{})
	if count(o.Next) != 3 || count(b.Next) != 3 || count(n.Next) != 3 {
		t.Fatal("cada listado debía dar 3 elementos")
	}
	mustNoErr(t, o.Err())
	mustNoErr(t, b.Err())
	mustNoErr(t, n.Err())
}

func TestIterPublicAndExplore(t *testing.T) {
	f := newFake(t)
	f.on("GET "+speechBase+"/voices/public", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("page")
		if p == "1" {
			fmt.Fprintf(w, `{"items":%s,"total":3,"page":1,"limit":2}`, itemsJSON("p", 0, 2))
		} else {
			fmt.Fprintf(w, `{"items":%s,"total":3,"page":2,"limit":2}`, itemsJSON("p", 2, 1))
		}
	})
	f.on("GET "+speechBase+"/voices/explore", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("page")
		if p == "1" {
			fmt.Fprintf(w, `{"items":%s,"total":3,"page":1,"limit":2}`, itemsJSON("e", 0, 2))
		} else {
			fmt.Fprintf(w, `{"items":%s,"total":3,"page":2,"limit":2}`, itemsJSON("e", 2, 1))
		}
	})
	c := newTestClient(t, f)
	pub := c.Speech.Voices.ListPublicAll(bg(), SpeechVoicesListPublicParams{Limit: 2, AgeRange: "adult"})
	exp := c.Speech.Voices.ExploreAll(bg(), SpeechVoicesExploreParams{Limit: 2, Gender: "female"})
	np, ne := 0, 0
	for pub.Next() {
		np++
	}
	for exp.Next() {
		ne++
	}
	mustNoErr(t, pub.Err())
	mustNoErr(t, exp.Err())
	if np != 3 || ne != 3 {
		t.Fatalf("públicas=%d explorar=%d", np, ne)
	}
	for _, r := range f.requests() {
		if strings.HasSuffix(r.Path, "/public") && r.Query("ageRange") != "adult" {
			t.Fatal("el filtro se perdió al paginar")
		}
		if strings.HasSuffix(r.Path, "/explore") && r.Query("gender") != "female" {
			t.Fatal("el filtro se perdió al paginar")
		}
	}
}

func TestIterPropagatesErrors(t *testing.T) {
	f := newFake(t)
	f.on("GET "+speechBase+"/audios", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "1" {
			fmt.Fprintf(w, `{"items":%s,"total":10,"page":1,"limit":2}`, itemsJSON("a", 0, 2))
			return
		}
		w.WriteHeader(500)
	})
	c := newTestClient(t, f)
	it := c.Speech.Audios.ListAll(bg(), SpeechAudiosListParams{Limit: 2})
	n := 0
	for it.Next() {
		n++
	}
	if n != 2 || it.Err() == nil || !strings.Contains(it.Err().Error(), "500") {
		t.Fatalf("n=%d err=%v", n, it.Err())
	}
	if it.Next() {
		t.Fatal("tras un error, Next sigue devolviendo false")
	}
}

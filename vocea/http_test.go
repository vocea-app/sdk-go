package vocea

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Los identificadores llegan del llamante y se interpolan en la ruta. Uno que
// lleve "/", "?" o "#" cambiaría la petición: la barra añadiría un segmento y
// la interrogación convertiría el resto en query. Escaparlos deja de ser una
// cortesía cuando el id viene de una base de datos ajena o de la entrada del
// usuario.
func TestLasRutasEscapanElIdentificador(t *testing.T) {
	casos := []struct {
		nombre   string
		id       string
		esperada string
	}{
		{"una barra no añade un segmento", "a/b", "/voices/a%2Fb"},
		{"una interrogación no abre la query", "a?x=1", "/voices/a%3Fx=1"},
		{"una almohadilla no corta la ruta", "a#b", "/voices/a%23b"},
		{"un espacio no rompe la petición", "a b", "/voices/a%20b"},
		{"un uuid normal viaja intacto", "8f14e45f-ceea-467a-9c1e-9d5d1a2c3b44", "/voices/8f14e45f-ceea-467a-9c1e-9d5d1a2c3b44"},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var recibida string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// EscapedPath conserva lo que viajó por el cable; r.URL.Path ya
				// viene decodificado y no serviría para distinguirlo.
				recibida = r.URL.EscapedPath()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"v1"}`))
			}))
			defer srv.Close()

			c2 := New("vca_test", WithBaseURL(srv.URL))
			if _, err := c2.Voices.Get(context.Background(), c.id); err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if recibida != c.esperada {
				t.Errorf("ruta = %q, se esperaba %q", recibida, c.esperada)
			}
		})
	}
}

// PlayURL no hace ninguna petición: compone la URL a mano, así que el escapado
// tiene que aplicarse ahí también.
func TestPlayURLEscapaElIdentificador(t *testing.T) {
	c := New("vca_test", WithBaseURL("https://api.test/v1"))
	u := c.Audios.PlayURL("a b/c")
	esperada := "https://api.test/v1/audios/a%20b%2Fc/play.mp3"
	if u != esperada {
		t.Errorf("PlayURL = %q, se esperaba %q", u, esperada)
	}
}

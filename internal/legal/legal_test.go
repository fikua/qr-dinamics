package legal

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"qrdinamics/internal/accounts"
	"qrdinamics/internal/privacy"
)

func serve(t *testing.T, path, accept string) (int, string, http.Header) {
	t.Helper()
	h, err := NewHandler(Info{ContactEmail: "hola@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	h.Routes(mux)
	r := httptest.NewRequest("GET", path, nil)
	if accept != "" {
		r.Header.Set("Accept-Language", accept)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w.Code, w.Body.String(), w.Header()
}

// Every legal text but the licences lives at fikua.com, in the reader's language.
func TestTextsLiveAtFikua(t *testing.T) {
	for _, lang := range []string{"ca", "es", "en"} {
		for slug, doc := range map[string]string{"avis-legal": "notice", "privacitat": "privacy", "termes": "terms", "cookies": "cookies"} {
			code, _, h := serve(t, "/legal/"+slug, lang)
			want := "https://fikua.com/" + lang + "/legal/qr-dinamics/" + doc + "/"
			if code != http.StatusFound || h.Get("Location") != want {
				t.Errorf("%s %s: %d %q", lang, slug, code, h.Get("Location"))
			}
		}
	}
	if code, _, h := serve(t, "/legal/", "es"); code != http.StatusSeeOther || h.Get("Location") != "https://fikua.com/es/legal/qr-dinamics/notice/" {
		t.Errorf("/legal/: %d %q", code, h.Get("Location"))
	}
	if code, _, _ := serve(t, "/legal/nope", ""); code != http.StatusNotFound {
		t.Errorf("unknown page: %d", code)
	}
}

func TestLicences(t *testing.T) {
	titles := map[string]string{"ca": "Llicències de tercers", "es": "Licencias de terceros", "en": "Third-party licences"}
	for lang, title := range titles {
		code, body, h := serve(t, "/legal/llicencies", lang)
		if code != http.StatusOK || !strings.Contains(body, "<h1>"+title+"</h1>") || !strings.Contains(body, `<html lang="`+lang+`">`) {
			t.Fatalf("%s: %d, wrong title or lang", lang, code)
		}
		if !strings.Contains(body, `href="https://fikua.com/`+lang+`/legal/qr-dinamics/privacy/"`) {
			t.Errorf("%s: the other texts are not linked at fikua.com", lang)
		}
		if !strings.Contains(body, "/brand/brand.css?v=") || !strings.Contains(body, "/legal/legal.css?v=") {
			t.Fatalf("%s: stylesheet URLs must be versioned (stale CDN cache)", lang)
		}
		if !strings.Contains(body, "<!--email_off-->") || h.Get("Content-Security-Policy") == "" {
			t.Fatalf("%s: e-mail obfuscation markers or CSP missing", lang)
		}
		if !strings.Contains(body, "SIL Open Font License") {
			t.Fatalf("%s: the Geist font licence must be shown", lang)
		}
	}
	if code, body, _ := serve(t, "/legal/legal.css", ""); code != http.StatusOK || !strings.Contains(body, "article") {
		t.Fatal("css")
	}
}

// The texts at fikua.com publish these facts: they must match what the code does.
func TestPublishedFactsMatchCode(t *testing.T) {
	if Version != accounts.LegalVersion {
		t.Fatalf("legal.Version %q != accounts.LegalVersion %q", Version, accounts.LegalVersion)
	}
	if got := time.Duration(ScanRetentionMonths) * 30 * 24 * time.Hour; got != privacy.ScanRetention {
		t.Fatalf("scan retention: page says %v, code purges after %v", got, privacy.ScanRetention)
	}
	if got := time.Duration(UnverifiedAccountDays) * 24 * time.Hour; got != privacy.UnverifiedRetention {
		t.Fatalf("unverified accounts: page says %v, code %v", got, privacy.UnverifiedRetention)
	}
	if !strings.Contains(thirdPartyLicenses, "github.com/jackc/pgx/v5") || !strings.Contains(thirdPartyLicenses, "Apache License") {
		t.Fatal("third-party licences file looks incomplete; run make licenses")
	}
}

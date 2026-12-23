// Package legal serves the third-party licences, and sends every other legal
// page to its text at fikua.com (fikua-website legal/qr-dinamics; fikua-docs
// docs/legal/README.md: every Fikua application uses the texts of fikua.com).
// Both binaries mount it: the panel for its users and the public redirect
// host for people who scan a code.
package legal

import (
	"bytes"
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"qrdinamics/internal/brand"
	"qrdinamics/internal/i18n"
)

// Version is the version of the terms and privacy policy. Keep it equal to
// accounts.LegalVersion (accounts record which version each owner accepted)
// and to the version that fikua-website legal/apps.js shows.
const Version = "2026-11-12"

// Retention values that the privacy policy at fikua.com publishes. They mirror
// the constants in internal/privacy (tested here): a change of either changes
// fikua-website legal/qr-dinamics/privacy.*.html too.
const (
	ScanRetentionMonths   = 24
	UnverifiedAccountDays = 30
	SessionDays           = 30
	BackupDays            = 30
)

// Info is what the pages need to know about the deployment.
type Info struct {
	ContactEmail string
}

//go:embed templates
var templateFS embed.FS

//go:embed legal.css
var css []byte

//go:embed third_party_licenses.txt
var thirdPartyLicenses string

// Page is one legal page.
type Page struct {
	Slug  string
	Title string
}

// Pages lists the legal pages in footer order.
var Pages = []Page{
	{"avis-legal", "Avís legal"},
	{"privacitat", "Política de privacitat"},
	{"termes", "Termes i condicions"},
	{"cookies", "Política de cookies"},
	{"llicencies", "Llicències de tercers"},
}

// licences is the only page served here.
const licences = "llicencies"

// AtFikua is the address of a page at fikua.com, in a language; "" for the
// licences, which stay here.
func AtFikua(lang i18n.Lang, slug string) string {
	doc, ok := map[string]string{"avis-legal": "notice", "privacitat": "privacy", "termes": "terms", "cookies": "cookies"}[slug]
	if !ok {
		return ""
	}
	return "https://fikua.com/" + string(lang) + "/legal/qr-dinamics/" + doc + "/"
}

type pageKey struct {
	lang i18n.Lang
	slug string
}

// Handler serves /legal/{page} and /legal/legal.css. The layout is shared;
// each language has its own page bodies in templates/<lang>/.
type Handler struct {
	info  Info
	pages map[pageKey]*template.Template
}

type pageData struct {
	Info
	Page               Page
	Lang               i18n.Lang
	Pages              []Page
	ThirdPartyLicenses string
	FontLicense        string
	Year               int
	BrandV, CSSV       string // asset versions for cache busting
}

// NewHandler parses the page templates of every language.
func NewHandler(info Info) (*Handler, error) {
	h := &Handler{info: info, pages: map[pageKey]*template.Template{}}
	for _, lang := range i18n.All {
		funcs := template.FuncMap{"legalURL": func(slug string) string {
			if url := AtFikua(lang, slug); url != "" {
				return url
			}
			return "/legal/" + slug
		}}
		t, err := template.New("layout.html").Funcs(brand.TemplateFuncs()).Funcs(i18n.Funcs(lang)).Funcs(funcs).
			ParseFS(templateFS, "templates/layout.html", "templates/"+string(lang)+"/"+licences+".html")
		if err != nil {
			return nil, err
		}
		h.pages[pageKey{lang, licences}] = t
	}
	return h, nil
}

// Routes registers the legal routes.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /legal/legal.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Write(css)
	})
	mux.HandleFunc("GET /legal/{page}", h.page)
	mux.HandleFunc("GET /legal/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, AtFikua(i18n.FromRequest(r), "avis-legal"), http.StatusSeeOther)
	})
}

func (h *Handler) page(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("page")
	lang := i18n.FromRequest(r)
	if url := AtFikua(lang, slug); url != "" {
		// 302: where the texts live is a decision that can change.
		http.Redirect(w, r, url, http.StatusFound)
		return
	}
	t, ok := h.pages[pageKey{lang, slug}]
	if !ok {
		http.NotFound(w, r)
		return
	}
	var page Page
	for _, p := range Pages {
		if p.Slug == slug {
			page = p
		}
	}
	data := pageData{
		Info: h.info, Page: page, Lang: lang, Pages: Pages,
		ThirdPartyLicenses: thirdPartyLicenses,
		FontLicense:        brand.FontLicense(),
		BrandV:             brand.Version,
		CSSV:               brand.Hash(css),
		Year:               time.Now().Year(),
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout.html", data); err != nil {
		slog.Error("render legal page", "page", slug, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Vary", "Cookie, Accept-Language")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; font-src 'self'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	buf.WriteTo(w)
}

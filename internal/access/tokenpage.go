package access

import (
	"html/template"
	"net/http"
	"strings"
)

// wantsPage reports whether r is a browser opening a page, not the dashboard calling the API.
func wantsPage(r *http.Request) bool {
	return r.Method == http.MethodGet && !strings.HasPrefix(r.URL.Path, "/api/") &&
		strings.Contains(r.Header.Get("Accept"), "text/html")
}

// tokenPage explains the 401 to a person: where the link is, and why it's needed.
func tokenPage(w http.ResponseWriter, r *http.Request, o Options, wrong bool) {
	scheme := "http"
	if o.TLS {
		scheme = "https"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusUnauthorized)
	_ = tokenTmpl.Execute(w, map[string]any{"Wrong": wrong, "Expose": o.Expose, "Base": scheme + "://" + r.Host + "/"})
}

var tokenTmpl = template.Must(template.New("token").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<title>Open Daraja Local from its link</title>
<style>
:root { --ground: #f6f8f7; --panel: #fff; --line: #dfe5e2; --fg: #141917; --muted: #4b5551;
  --sunk: #eef2f0; --accent: #0b7a43; }
@media (prefers-color-scheme: dark) {
  :root { --ground: #0c0f0e; --panel: #141917; --line: #232a27; --fg: #e9eeec; --muted: #aeb8b3;
    --sunk: #101412; --accent: #3ddc84; }
}
* { box-sizing: border-box; }
body { margin: 0; min-height: 100vh; display: grid; place-items: center; padding: 24px;
  background: var(--ground); color: var(--fg);
  font: 15px/1.6 ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif; }
main { width: 100%; max-width: 34rem; background: var(--panel); border: 1px solid var(--line);
  border-radius: 12px; padding: 28px 32px; }
.mark { font-size: 13px; font-weight: 600; letter-spacing: 0.02em; color: var(--accent); margin: 0 0 12px; }
h1 { font-size: 20px; line-height: 1.3; margin: 0 0 12px; text-wrap: balance; }
p { margin: 0 0 12px; color: var(--muted); }
p:last-child { margin-bottom: 0; }
code { font: 13px/1.5 ui-monospace, "SF Mono", Menlo, Consolas, monospace; color: var(--fg);
  background: var(--sunk); border: 1px solid var(--line); border-radius: 6px; padding: 1px 6px; white-space: nowrap; }
code.url { white-space: normal; overflow-wrap: anywhere; }
</style>
</head>
<body>
<main>
<p class="mark">Daraja Local</p>
{{if .Wrong}}<h1>This link’s token doesn’t match</h1>{{else}}<h1>This browser doesn’t have Daraja Local’s access token</h1>{{end}}
<p>The dashboard only answers browsers that bring its access token, so nobody else can see your projects and keys.</p>
{{if .Expose}}<p>Open the link that <code>daraja-local</code> printed in the terminal when it started. It looks like
<code class="url">{{.Base}}?token=…</code>, and this browser remembers it after the first visit.</p>
<p>With <code>-expose</code>, Daraja Local makes a new link each time it starts, so links from earlier runs stop working.</p>
{{else}}<p>Daraja Local gives the token to the browser it opens when it starts, and that browser keeps it.
Run <code>daraja-local</code> again to open the dashboard with it.</p>
<p>To use this browser too, add the token kept in <code>~/.daraja-local/token</code> to this address:
<code class="url">{{.Base}}?token=…</code></p>
{{end}}</main>
</body>
</html>
`))

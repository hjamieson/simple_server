package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"
)

// fileServer serves files from root, and renders a clickable listing
// for any directory (instead of serving index.html).
func fileServer(root http.FileSystem) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean("/" + r.URL.Path)

		f, err := root.Open(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()

		info, err := f.Stat()
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if !info.IsDir() {
			// Serve directly (http.FileServer would redirect /index.html to /).
			http.ServeContent(w, r, info.Name(), info.ModTime(), f)
			return
		}

		// Directories need a trailing slash so relative links work.
		if !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
			return
		}

		entries, err := f.Readdir(-1)
		if err != nil {
			http.Error(w, "cannot read directory", http.StatusInternalServerError)
			return
		}
		renderListing(w, p, entries)
	})
}

type entry struct {
	Name     string
	Href     string
	IsDir    bool
	Size     string
	Modified string
}

type listingData struct {
	Path    string
	Parent  bool
	Entries []entry
}

func renderListing(w http.ResponseWriter, dir string, infos []fs.FileInfo) {
	sort.Slice(infos, func(i, j int) bool {
		if infos[i].IsDir() != infos[j].IsDir() {
			return infos[i].IsDir()
		}
		return strings.ToLower(infos[i].Name()) < strings.ToLower(infos[j].Name())
	})

	data := listingData{Path: dir, Parent: dir != "/"}
	for _, fi := range infos {
		name := fi.Name()
		if strings.HasPrefix(name, ".") {
			continue // skip hidden files
		}
		e := entry{
			Name:     name,
			Href:     "./" + (&url.URL{Path: name}).EscapedPath(),
			IsDir:    fi.IsDir(),
			Modified: fi.ModTime().Format(time.DateTime),
		}
		if fi.IsDir() {
			e.Href += "/"
			e.Size = "—"
		} else {
			e.Size = humanSize(fi.Size())
		}
		data.Entries = append(data.Entries, e)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := listingTmpl.Execute(w, data); err != nil {
		log.Printf("render listing: %v", err)
	}
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

var listingTmpl = template.Must(template.New("listing").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Index of {{.Path}}</title>
<style>
  :root { color-scheme: light dark; --fg:#1f2328; --muted:#656d76; --bg:#fff; --row:#f6f8fa; --link:#0969da; --border:#d0d7de; }
  @media (prefers-color-scheme: dark) {
    :root { --fg:#e6edf3; --muted:#8d96a0; --bg:#0d1117; --row:#161b22; --link:#4493f8; --border:#30363d; }
  }
  body { margin:0; padding:24px 16px; background:var(--bg); color:var(--fg);
         font:15px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; }
  main { max-width:860px; margin:0 auto; }
  h1 { font-size:20px; font-weight:600; margin:0 0 16px; word-break:break-all; }
  table { width:100%; border-collapse:collapse; border:1px solid var(--border); border-radius:6px; overflow:hidden; }
  th, td { padding:8px 12px; text-align:left; border-bottom:1px solid var(--border); }
  th { font-size:13px; color:var(--muted); font-weight:500; background:var(--row); }
  tr:last-child td { border-bottom:none; }
  tbody tr:hover { background:var(--row); }
  td.num, th.num { text-align:right; white-space:nowrap; color:var(--muted); font-variant-numeric:tabular-nums; }
  a { color:var(--link); text-decoration:none; word-break:break-all; }
  a:hover { text-decoration:underline; }
  .icon { display:inline-block; width:1.4em; }
  .empty { color:var(--muted); text-align:center; padding:24px; }
  @media (max-width:560px) { .mod { display:none; } }
</style>
</head>
<body>
<main>
  <h1>Index of {{.Path}}</h1>
  <table>
    <thead><tr><th>Name</th><th class="num">Size</th><th class="num mod">Modified</th></tr></thead>
    <tbody>
    {{if .Parent}}<tr><td><span class="icon">↩</span><a href="../">Parent directory</a></td><td class="num"></td><td class="num mod"></td></tr>{{end}}
    {{range .Entries}}
      <tr>
        <td><span class="icon">{{if .IsDir}}📁{{else}}📄{{end}}</span><a href="{{.Href}}">{{.Name}}{{if .IsDir}}/{{end}}</a></td>
        <td class="num">{{.Size}}</td>
        <td class="num mod">{{.Modified}}</td>
      </tr>
    {{else}}
      <tr><td colspan="3" class="empty">This folder is empty.</td></tr>
    {{end}}
    </tbody>
  </table>
</main>
</body>
</html>
`))

package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
)

//go:embed static/thumbnail.jpg
var static embed.FS

const (
	eventURL = "https://www.vintagechurchla.com/events-south-bay#calendar-9c759b62-a0c7-458b-9f74-cd2d6ed99e60-event-2117bed7-3e2a-4a11-98d8-c363130a48f4"
	title    = "EVENTS SB — Long Beach Rescue Mission"
)

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>{{.Title}}</title>
<meta property="og:type" content="website">
<meta property="og:title" content="{{.Title}}">
<meta property="og:url" content="{{.BaseURL}}">
<meta property="og:image" content="{{.BaseURL}}/thumbnail.jpg">
<meta property="og:image:type" content="image/jpeg">
<meta property="og:image:width" content="800">
<meta property="og:image:height" content="500">
<meta name="twitter:card" content="summary_large_image">
<meta http-equiv="refresh" content="0; url={{.EventURL}}">
</head>
<body>
<p><a href="{{.EventURL}}">{{.Title}}</a></p>
<script>location.replace({{.EventURL}});</script>
</body>
</html>
`))

func main() {
	baseURL := getenv("BASE_URL", "https://vintage.andrewrobles.com")
	addr := ":" + getenv("PORT", "8080")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		err := page.Execute(w, map[string]string{
			"Title":    title,
			"BaseURL":  baseURL,
			"EventURL": eventURL,
		})
		if err != nil {
			log.Println(err)
		}
	})
	mux.HandleFunc("GET /thumbnail.jpg", func(w http.ResponseWriter, r *http.Request) {
		data, _ := static.ReadFile("static/thumbnail.jpg")
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(data)
	})

	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

package main

import (
		"html/template"
        "log"
        "net/http"
        "os"
		"time"
)

var commitHash = "dev"

type pageData struct {
	Title		string
	StartedAt	string
	ActivePath	string
	Commit		string
}

func main() {
    startedAt := time.Now().Format("2006-01-02 15:04:05 MST")

    port := os.Getenv("PORT")
    if port == "" {
        port = "5001"    
    }

	homeTmpl := template.Must(template.ParseFiles("templates/base.html", "templates/index.html"))
	aboutTmpl := template.Must(template.ParseFiles("templates/base.html", "templates/about.html"))

	render := func(w http.ResponseWriter, tmpl *template.Template, data pageData) {
		if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
			log.Printf("template execute error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		render(w, homeTmpl, pageData{
			Title:     "Home",
			StartedAt: startedAt,
			ActivePath: "/",
			Commit:		commitHash,
		})
	})

	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		render(w, aboutTmpl, pageData{
			Title:     	"About",
			StartedAt: 	startedAt,
			ActivePath: "/about",
			Commit:		commitHash,
		})
	})

	
	addr := "127.0.0.1:" + port
    log.Printf("listening on http://%s", addr)
    log.Fatal(http.ListenAndServe(addr, mux))
}

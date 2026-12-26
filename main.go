package main

import (
		"html/template"
        "log"
        "net/http"
        "os"
		"time"
)

var commitHash = "dev"
const repoURL = "https://github.com/Norcinu/mrgleed-web"

type userView struct {
	Name	string
	Avatar	string
}

type pageData struct {
	Title		string
	Message		string
	StartedAt	string
	ActivePath	string
	Commit		string
	RepoURL		string
	Year		int
	User		*userView
}

func main() {
    startedAt := time.Now().Format("2006-01-02 15:04:05 MST")

    port := os.Getenv("PORT")
    if port == "" {
        port = "5001"    
    }

	homeTmpl 	:= template.Must(template.ParseFiles("templates/base.html", "templates/index.html"))
	aboutTmpl 	:= template.Must(template.ParseFiles("templates/base.html", "templates/about.html"))
	stubTmpl 	:= template.Must(template.ParseFiles("templates/base.html", "templates/stub.html"))

	render := func(w http.ResponseWriter, tmpl *template.Template, data pageData) {
		data.Commit = commitHash
		data.RepoURL = repoURL
		data.Year = time.Now().Year()
		data.StartedAt = startedAt
		
		// Temp user for dev purposes.
		data.User = &userView {
			Name:	"mrgleed",
			Avatar:	"/static/default-avatar.svg",
		}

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
			Title:      "mrgleed",
			ActivePath: "/",
		})
	})

	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		render(w, aboutTmpl, pageData{
			Title:      "Credits",
			ActivePath: "/about",
		})
	})

	stub := func(path, title, msg string) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			render(w, stubTmpl, pageData{
				Title:      title,
				Message:    msg,
				ActivePath: path,
			})
		})
	}

	stub("/play", "New Game", "2D vertical-scrolling space shooter canvas goes here.")
	stub("/load", "Load Game", "Saved runs and checkpoints will appear here.")
	stub("/scores", "High Scores", "Leaderboard entries will appear here.")
	stub("/profile", "Profile", "Player stats, avatar, and pilot info will appear here.")
	stub("/settings", "Settings", "Audio, controls, and display preferences will appear here.")
	stub("/logout", "Log Out", "Session logout will be wired up once real auth is added.")
	stub("/login", "Log In", "Login form will be wired up once real auth is added.")
	
	addr := "127.0.0.1:" + port
    log.Printf("listening on http://%s", addr)
    log.Fatal(http.ListenAndServe(addr, mux))
}

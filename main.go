package main

import (
	"log"
	"net/http"
)

func main() {
	if err := loadConfig(".env"); err != nil {
		log.Fatal(err)
	}
	loadTemplates()
	if err := initStore("chronos.db"); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	//pages
	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/departures", departuresHandler)
	mux.HandleFunc("/how-it-works", howItWorksHandler)
	mux.HandleFunc("/chrono-band", bandHandler)
	mux.HandleFunc("/book", bookHandler)
	mux.HandleFunc("/bureau", bureauHandler)
	mux.HandleFunc("/bureau/login", bureauLoginHandler)
	mux.HandleFunc("/bureau/logout", bureauLogoutHandler)
	mux.HandleFunc("/bureau/timeline", bureauTimelineHandler)
	mux.HandleFunc("/bureau/cases", bureauCasesHandler)
	mux.HandleFunc("/bureau/manifests", bureauManifestsHandler)

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	//consumer
	mux.HandleFunc("/api/destinations", apiDestinations)
	mux.HandleFunc("/api/testimonials", apiTestimonials)
	mux.HandleFunc("/api/book", apiBook)
	mux.HandleFunc("/api/bookings", requireBureauAuth(apiBookings))

	//bureau
	mux.HandleFunc("/api/bureau/cases", requireBureauAuth(apiBureauCases))
	mux.HandleFunc("/api/bureau/agents", requireBureauAuth(apiBureauAgents))
	mux.HandleFunc("/api/bureau/stability", requireBureauAuth(apiBureauStability))
	mux.HandleFunc("/api/bureau/log", requireBureauAuth(apiBureauLog))
	mux.HandleFunc("/api/bureau/timeline", requireBureauAuth(apiBureauTimeline))
	mux.HandleFunc("/api/bureau/timeline/", requireBureauAuth(apiBureauTimelineAction))

	log.Println("serving on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

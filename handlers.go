package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

var templates *template.Template

func loadTemplates() {
	files, err := filepath.Glob("templates/*.html")
	if err != nil {
		panic(err)
	}
	bureauFiles, err := filepath.Glob("templates/bureau/*.html")
	if err != nil {
		panic(err)
	}
	files = append(files, bureauFiles...)
	templates = template.Must(template.ParseFiles(files...))
}

type pageData struct {
	Year int
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if err := templates.ExecuteTemplate(w, "index.html", pageData{Year: time.Now().Year()}); err != nil {
		log.Println("template error:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func consumerPage(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := templates.ExecuteTemplate(w, name, pageData{Year: time.Now().Year()}); err != nil {
			log.Println("template error:", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	}
}

var departuresHandler = consumerPage("departures.html")
var howItWorksHandler = consumerPage("how-it-works.html")
var bandHandler = consumerPage("band.html")
var bookHandler = consumerPage("book.html")

func bureauHandler(w http.ResponseWriter, r *http.Request) {
	if isBureauAuthenticated(r) {
		http.Redirect(w, r, "/bureau/timeline", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		if !validBureauPassword(r.FormValue("password")) {
			renderBureauPage(w, "login.html", map[string]any{"Year": time.Now().Year(), "Error": "Credential rejected."})
			return
		}
		setBureauSession(w)
		http.Redirect(w, r, "/bureau/timeline", http.StatusSeeOther)
		return
	}
	renderBureauPage(w, "login.html", map[string]any{"Year": time.Now().Year()})
}

func bureauLoginHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/bureau", http.StatusSeeOther)
}

func bureauLogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	clearBureauSession(w)
	http.Redirect(w, r, "/bureau", http.StatusSeeOther)
}

func bureauTimelineHandler(w http.ResponseWriter, r *http.Request) {
	renderProtectedBureauPage(w, r, "timeline.html")
}
func bureauCasesHandler(w http.ResponseWriter, r *http.Request) {
	renderProtectedBureauPage(w, r, "cases.html")
}
func bureauManifestsHandler(w http.ResponseWriter, r *http.Request) {
	renderProtectedBureauPage(w, r, "manifests.html")
}

func renderProtectedBureauPage(w http.ResponseWriter, r *http.Request, name string) {
	if !isBureauAuthenticated(r) {
		http.Redirect(w, r, "/bureau", http.StatusSeeOther)
		return
	}
	renderBureauPage(w, name, map[string]any{"Year": time.Now().Year()})
}

func renderBureauPage(w http.ResponseWriter, name string, data any) {
	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	writeJSON(w, map[string]string{"error": message})
}

func apiDestinations(w http.ResponseWriter, r *http.Request) {
	result, err := destinationsFromStore()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not load destinations")
		return
	}
	writeJSON(w, result)
}

func apiTestimonials(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, testimonials)
}

func apiBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body struct {
		DestinationID string `json:"destination_id"`
		Traveler      string `json:"traveler"`
		Email         string `json:"email"`
		TravelDate    string `json:"travel_date"`
		Travelers     int    `json:"travelers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad request")
		return
	}
	if body.Traveler == "" || body.Email == "" || body.TravelDate == "" || body.Travelers < 1 || body.Travelers > 8 {
		writeAPIError(w, http.StatusBadRequest, "traveler, email, travel date, and 1–8 travelers are required")
		return
	}
	destination, ok := destinationByID(body.DestinationID)
	if !ok || destination.Status == "Sold Out" {
		writeAPIError(w, http.StatusBadRequest, "that departure is not available")
		return
	}
	booking, err := saveBooking(Booking{
		DestinationID: body.DestinationID, Destination: destination.Name, Era: destination.Era,
		Traveler: body.Traveler, Email: body.Email, TravelDate: body.TravelDate, Travelers: body.Travelers,
		Status: "pending review",
	})
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not save booking")
		return
	}
	writeJSON(w, booking)
}

func apiBookings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	result, err := bookings()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not load bookings")
		return
	}
	writeJSON(w, result)
}

func apiBureauCases(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, cases)
}

func apiBureauAgents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, agents)
}

func apiBureauStability(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, stabilitySeries())
}

func apiBureauLog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, recentLog())
}

func apiBureauTimeline(w http.ResponseWriter, r *http.Request) {
	result, err := timelineBranches()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not load timeline")
		return
	}
	writeJSON(w, result)
}

func apiBureauTimelineAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/bureau/timeline/")
	if !strings.HasSuffix(path, "/prune") {
		writeAPIError(w, http.StatusNotFound, "unknown timeline action")
		return
	}
	branch, err := pruneTimelineBranch(strings.TrimSuffix(path, "/prune"))
	if errors.Is(err, sql.ErrNoRows) {
		writeAPIError(w, http.StatusNotFound, "timeline branch not found")
		return
	}
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, branch)
}

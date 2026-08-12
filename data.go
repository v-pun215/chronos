package main

import "time"

// seed data
type Destination struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Era      string `json:"era"`
	Category string `json:"category"`
	Status   string `json:"status"`
	Gate     string `json:"gate"`
	Blurb    string `json:"blurb"`
	Price    string `json:"price"`
}

type Testimonial struct {
	Name  string `json:"name"`
	Trip  string `json:"trip"`
	Quote string `json:"quote"`
}

var seedDestinations = []Destination{
	{"MER-1504-FLR", "Renaissance Florence", "1504 CE", "Historical", "Boarding", "Gate 3", "Watch Michelangelo unveil David in the Piazza della Signoria.", "4,200 ch"},
	{"MER-66M-CRT", "Cretaceous Wetlands", "66,000,000 BCE", "Prehistoric", "Boarding", "Gate 9", "Guided viewing platform overlooking a Triceratops herd.", "6,800 ch"},
	{"MER-2560-GIZ", "Giza Under Construction", "2560 BCE", "Historical", "Delayed", "Gate 1", "See the Great Pyramid's outer casing stones set in place.", "5,100 ch"},
	{"MER-1940-LDN", "London, the Blitz", "1940 CE", "Historical", "Boarding", "Gate 6", "A shielded rooftop vigil above wartime London. Escort mandatory.", "3,950 ch"},
	{"MER-1969-APL", "Apollo 11 Launch", "1969 CE", "Modern", "Sold Out", "Gate 4", "Cape Canaveral, T-minus zero, from the press viewing berm.", "7,400 ch"},
	{"MER-1350-SMK", "Silk Road, Samarkand", "1350 CE", "Historical", "Boarding", "Gate 2", "Trade caravans, spice markets, and the Registan at dusk.", "3,600 ch"},
	{"MER-0079-POM", "Pompeii, Pre-Eruption", "79 CE", "Historical", "Final Call", "Gate 7", "One market morning before Vesuvius. Strict 40-minute window.", "4,750 ch"},
	{"MER-1893-CHI", "Chicago World's Fair", "1893 CE", "Modern", "Boarding", "Gate 5", "The White City by night, electric and impossible.", "3,100 ch"},
}

var seedBookings = []Booking{
	{ID: "BK-1048", Confirmation: "MER-7K4Q2P", DestinationID: "MER-1504-FLR", Traveler: "Amina Bello", Email: "amina@example.com", TravelDate: "2026-09-18", Travelers: 2, Status: "CLEARED", CreatedAt: "2026-08-08T09:14:00Z"},
	{ID: "BK-1047", Confirmation: "MER-2N8X6R", DestinationID: "MER-66M-CRT", Traveler: "Jonas Reed", Email: "jonas@example.com", TravelDate: "2026-08-21", Travelers: 1, Status: "PENDING REVIEW", CreatedAt: "2026-08-07T16:42:00Z"},
}

var seedTimelineBranches = []TimelineBranch{
	{ID: "BR-1815-AX", Label: "The Waterloo Resupply", Origin: "1815 CE · Waterloo", Description: "An unregistered courier delivered gunpowder to the losing flank.", Severity: "CRITICAL", Status: "ACTIVE", BranchIndex: 1, DetectedAt: "2 cycles ago"},
	{ID: "BR-1929-VN", Label: "The Vance Dividend", Origin: "1929 CE · New York", Description: "A revoked license holder placed an advance market warning.", Severity: "MODERATE", Status: "ACTIVE", BranchIndex: 2, DetectedAt: "5 cycles ago"},
	{ID: "BR-0048-AR", Label: "The Alexandria Retrieval", Origin: "48 BCE · Alexandria", Description: "An archivist attempted to remove texts from their historical path.", Severity: "CRITICAL", Status: "ACTIVE", BranchIndex: 3, DetectedAt: "6 cycles ago"},
	{ID: "BR-1969-KS", Label: "Cape Signal Echo", Origin: "1969 CE · Cape Canaveral", Description: "A foreign chrono-band signal is repeating near the launch complex.", Severity: "MODERATE", Status: "ACTIVE", BranchIndex: 4, DetectedAt: "14 cycles ago"},
}

var testimonials = []Testimonial{
	{"R. Okonkwo-Lin", "Cretaceous Wetlands", "The band translated the field guide's tracking notes in real time. I had never felt so small—or so well looked after."},
	{"P. Adeyemi", "Renaissance Florence", "Standing behind Michelangelo's scaffolding changed how I look at every museum. The city felt alive, complicated, and completely present."},
	{"S. Marchetti", "Silk Road, Samarkand", "I came back with no souvenirs, only a holographic dusk and a new idea of how connected the world has always been."},
	{"Dr. N. Voss", "Giza Under Construction", "Our students spent forty minutes watching a ramp crew solve a problem that had looked abstract in every textbook."},
	{"M. Ndlovu", "Chicago World's Fair", "The return briefing was almost as good as the trip. We were still unpacking what we saw on the train home."},
}

type Case struct {
	ID         string `json:"id"`
	Suspect    string `json:"suspect"`
	Era        string `json:"era"`
	Divergence string `json:"divergence"`
	Severity   string `json:"severity"`
	Status     string `json:"status"`
	Agent      string `json:"agent"`
	Opened     string `json:"opened"`
}

type Agent struct {
	Name       string `json:"name"`
	Badge      string `json:"badge"`
	Status     string `json:"status"`
	Assignment string `json:"assignment"`
}

type StabilityPoint struct {
	Cycle   int     `json:"cycle"`
	Index   float64 `json:"index"` //0 to 100 stability
	Anomaly bool    `json:"anomaly"`
}

type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
}

var cases = []Case{
	{"TPB-2231", "Unregistered courier, alias \"Falstaff\"", "1815 CE — Waterloo", "Attempted resupply of gunpowder to the losing flank", "Critical", "Open", "Agent Okafor", "2 cycles ago"},
	{"TPB-2229", "M. Vance (revoked license)", "1929 CE — New York", "Insider trading tip dropped ahead of the crash", "Moderate", "Contained", "Agent Reyes", "5 cycles ago"},
	{"TPB-2225", "Unknown, alias \"The Archivist\"", "48 BCE — Alexandria", "Unauthorized retrieval of scrolls slated for the fire", "Critical", "Open", "Agent Solheim", "6 cycles ago"},
	{"TPB-2218", "Tour overstay, D. Marsh (MER-0079-POM)", "79 CE — Pompeii", "Refused evac past the 40-minute window", "Low", "Resolved", "Agent Okafor", "11 cycles ago"},
	{"TPB-2211", "Unregistered device signature", "1969 CE — Cape Canaveral", "Foreign chrono-band pinged near the VAB", "Moderate", "Open", "Agent Nkemelu", "14 cycles ago"},
}

var agents = []Agent{
	{"Agent D. Okafor", "TPB-0114", "Pursuit", "TPB-2231, 1815 Waterloo"},
	{"Agent L. Reyes", "TPB-0098", "Standby", "Case review, 1929 New York"},
	{"Agent K. Solheim", "TPB-0142", "Active", "TPB-2225, 48 BCE Alexandria"},
	{"Agent T. Nkemelu", "TPB-0155", "Active", "TPB-2211, Cape Canaveral"},
	{"Agent H. Bassey", "TPB-0163", "Standby", "Gate inspection rotation"},
}

func stabilitySeries() []StabilityPoint {
	base := []float64{96, 95, 97, 94, 91, 93, 96, 97, 95, 92, 88, 90, 94, 96, 97, 95, 93, 90, 86, 91, 94, 96, 95, 97}
	anomalyCycles := map[int]bool{4: true, 10: true, 18: true}
	points := make([]StabilityPoint, len(base))
	for i, v := range base {
		points[i] = StabilityPoint{Cycle: i + 1, Index: v, Anomaly: anomalyCycles[i]}
	}
	return points

}

func recentLog() []LogEntry {
	now := time.Now()
	fmtT := func(minsAgo int) string {
		return now.Add(-time.Duration(minsAgo) * time.Minute).Format("15:04:05")
	}
	return []LogEntry{
		{fmtT(1), "INFO", "Gate 3 (1504 CE) checksum verified, timeline nominal."},

		{fmtT(4), "WARN", "Chrono-band TPB-0114 outside geofence, 1815 Waterloo."},
		{fmtT(9), "ALERT", "Divergence spike detected, TPB-2231 escalated to Critical."},

		{fmtT(15), "INFO", "Stasis lock released, subject cleared, 1893 Chicago."},
		{fmtT(23), "INFO", "Routine sweep complete, 79 CE Pompeii, no drift."},
		{fmtT(31), "WARN", "Unregistered device signature near VAB, 1969 CE."},
		{fmtT(47), "INFO", "Agent Solheim checked in, 48 BCE Alexandria."},
	}
}

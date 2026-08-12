package main

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Booking struct {
	ID            string `json:"id"`
	Confirmation  string `json:"confirmation"`
	DestinationID string `json:"destination_id"`
	Destination   string `json:"destination"`
	Era           string `json:"era"`
	Traveler      string `json:"traveler"`
	Email         string `json:"email"`
	TravelDate    string `json:"travel_date"`
	Travelers     int    `json:"travelers"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

type TimelineBranch struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Origin      string `json:"origin"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Status      string `json:"status"`
	BranchIndex int    `json:"branch_index"`
	DetectedAt  string `json:"detected_at"`
}

var store *sql.DB

func initStore(path string) error {
	var err error
	store, err = sql.Open("sqlite", path)
	if err != nil {
		return err
	}

	statements := []string{
		`PRAGMA foreign_keys = ON`,
		`CREATE TABLE IF NOT EXISTS destinations (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			era TEXT NOT NULL,
			category TEXT NOT NULL,
			status TEXT NOT NULL,
			gate TEXT NOT NULL,
			blurb TEXT NOT NULL,
			price TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS bookings (
			id TEXT PRIMARY KEY,
			confirmation TEXT UNIQUE NOT NULL,
			destination_id TEXT NOT NULL REFERENCES destinations(id),
			traveler TEXT NOT NULL,
			email TEXT NOT NULL,
			travel_date TEXT NOT NULL,
			travelers INTEGER NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS timeline_branches (
			id TEXT PRIMARY KEY,
			label TEXT NOT NULL,
			origin TEXT NOT NULL,
			description TEXT NOT NULL,
			severity TEXT NOT NULL,
			status TEXT NOT NULL,
			branch_index INTEGER NOT NULL,
			detected_at TEXT NOT NULL
		)`,
	}
	for _, statement := range statements {
		if _, err := store.Exec(statement); err != nil {
			return err
		}
	}

	var count int
	if err := store.QueryRow("SELECT COUNT(*) FROM destinations").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		for _, destination := range seedDestinations {
			if _, err := store.Exec(`INSERT INTO destinations
				(id, name, era, category, status, gate, blurb, price)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				destination.ID, destination.Name, destination.Era, destination.Category,
				destination.Status, destination.Gate, destination.Blurb, destination.Price); err != nil {
				return err
			}
		}
	}

	if err := store.QueryRow("SELECT COUNT(*) FROM bookings").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		for _, booking := range seedBookings {
			if _, err := store.Exec(`INSERT INTO bookings
				(id, confirmation, destination_id, traveler, email, travel_date, travelers, status, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				booking.ID, booking.Confirmation, booking.DestinationID, booking.Traveler,
				booking.Email, booking.TravelDate, booking.Travelers, booking.Status, booking.CreatedAt); err != nil {
				return err
			}
		}
	}

	if err := store.QueryRow("SELECT COUNT(*) FROM timeline_branches").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		for _, branch := range seedTimelineBranches {
			if _, err := store.Exec(`INSERT INTO timeline_branches
				(id, label, origin, description, severity, status, branch_index, detected_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				branch.ID, branch.Label, branch.Origin, branch.Description, branch.Severity, branch.Status, branch.BranchIndex, branch.DetectedAt); err != nil {
				return err
			}
		}
	}
	return store.Ping()
}

func destinationsFromStore() ([]Destination, error) {
	rows, err := store.Query(`SELECT id, name, era, category, status, gate, blurb, price
		FROM destinations ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Destination
	for rows.Next() {
		var destination Destination
		if err := rows.Scan(&destination.ID, &destination.Name, &destination.Era, &destination.Category,
			&destination.Status, &destination.Gate, &destination.Blurb, &destination.Price); err != nil {
			return nil, err
		}
		result = append(result, destination)
	}
	return result, rows.Err()
}

func destinationByID(id string) (Destination, bool) {
	var destination Destination
	err := store.QueryRow(`SELECT id, name, era, category, status, gate, blurb, price
		FROM destinations WHERE id = ?`, id).Scan(
		&destination.ID, &destination.Name, &destination.Era, &destination.Category,
		&destination.Status, &destination.Gate, &destination.Blurb, &destination.Price)
	return destination, err == nil
}

func saveBooking(booking Booking) (Booking, error) {
	booking.ID = fmt.Sprintf("BK-%d", time.Now().UnixNano())
	booking.Confirmation = "MER-" + randomToken(6)
	booking.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	_, err := store.Exec(`INSERT INTO bookings
		(id, confirmation, destination_id, traveler, email, travel_date, travelers, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		booking.ID, booking.Confirmation, booking.DestinationID, booking.Traveler, booking.Email,
		booking.TravelDate, booking.Travelers, booking.Status, booking.CreatedAt)
	return booking, err
}

func bookings() ([]Booking, error) {
	rows, err := store.Query(`SELECT b.id, b.confirmation, b.destination_id, d.name, d.era,
		b.traveler, b.email, b.travel_date, b.travelers, b.status, b.created_at
		FROM bookings b JOIN destinations d ON d.id = b.destination_id
		ORDER BY b.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Booking
	for rows.Next() {
		var booking Booking
		if err := rows.Scan(&booking.ID, &booking.Confirmation, &booking.DestinationID, &booking.Destination,
			&booking.Era, &booking.Traveler, &booking.Email, &booking.TravelDate, &booking.Travelers,
			&booking.Status, &booking.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, booking)
	}
	return result, rows.Err()
}

func randomToken(length int) string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	result := make([]byte, length)
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "PENDING"
	}
	for index, value := range bytes {
		result[index] = alphabet[int(value)%len(alphabet)]
	}
	return string(result)
}

func timelineBranches() ([]TimelineBranch, error) {
	rows, err := store.Query(`SELECT id, label, origin, description, severity, status, branch_index, detected_at
		FROM timeline_branches ORDER BY branch_index`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []TimelineBranch
	for rows.Next() {
		var branch TimelineBranch
		if err := rows.Scan(&branch.ID, &branch.Label, &branch.Origin, &branch.Description, &branch.Severity, &branch.Status, &branch.BranchIndex, &branch.DetectedAt); err != nil {
			return nil, err
		}
		result = append(result, branch)
	}
	return result, rows.Err()
}

func pruneTimelineBranch(id string) (TimelineBranch, error) {
	result, err := store.Exec(`UPDATE timeline_branches SET status = 'PRUNED' WHERE id = ? AND status = 'ACTIVE'`, id)
	if err != nil {
		return TimelineBranch{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return TimelineBranch{}, err
	}
	if affected == 0 {
		return TimelineBranch{}, sql.ErrNoRows
	}
	var branch TimelineBranch
	err = store.QueryRow(`SELECT id, label, origin, description, severity, status, branch_index, detected_at
		FROM timeline_branches WHERE id = ?`, id).Scan(&branch.ID, &branch.Label, &branch.Origin, &branch.Description, &branch.Severity, &branch.Status, &branch.BranchIndex, &branch.DetectedAt)
	return branch, err
}

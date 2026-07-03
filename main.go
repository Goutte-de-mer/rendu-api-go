package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------
// Structures de données
// ---------------------------------------------------------------------

type Prestation struct {
	ID           int     `json:"id"`
	Nom          string  `json:"nom"`
	DureeMinutes int     `json:"dureeMinutes"`
	Prix         float64 `json:"prix"`
}

type Seance struct {
	ID           int    `json:"id"`
	PrestationID int    `json:"prestationId"`
	Jour         string `json:"jour"`  // format "2026-07-10"
	Heure        string `json:"heure"` // format "14:00"
	CapaciteMax  int    `json:"capaciteMax"`
}

type Reservation struct {
	ID          int    `json:"id"`
	SeanceID    int    `json:"seanceId"`
	ClientNom   string `json:"clientNom"`
	ClientEmail string `json:"clientEmail"`
}

// Fausse BDD
var prestations = []Prestation{
	{ID: 1, Nom: "Pose vernis semi-permanent", DureeMinutes: 45, Prix: 35},
	{ID: 2, Nom: "Massage relaxant", DureeMinutes: 60, Prix: 55},
	{ID: 3, Nom: "Extension de cils", DureeMinutes: 90, Prix: 70},
}

var seances = []Seance{
	{ID: 1, PrestationID: 1, Jour: "2026-07-10", Heure: "10:00", CapaciteMax: 2},
	{ID: 2, PrestationID: 2, Jour: "2026-07-10", Heure: "14:00", CapaciteMax: 1},
	{ID: 3, PrestationID: 3, Jour: "2026-07-11", Heure: "09:30", CapaciteMax: 3},
}

var reservations = []Reservation{}

// Compteurs d'ID pour les nouvelles prestations, séances et réservations
var prochainPrestationID = 4
var prochainSeanceID = 4
var prochainReservationID = 1

// ---------------------------------------------------------------------
// Fonctions utilitaires
// ---------------------------------------------------------------------

func placesRestantes(seance Seance) int {
	reservees := 0
	for _, r := range reservations {
		if r.SeanceID == seance.ID {
			reservees++
		}
	}
	restantes := seance.CapaciteMax - reservees
	if restantes < 0 {
		return 0
	}
	return restantes
}

func trouverPrestation(id int) (*Prestation, int) {
	for i := range prestations {
		if prestations[i].ID == id {
			return &prestations[i], i
		}
	}
	return nil, -1
}

func trouverSeance(id int) (*Seance, int) {
	for i := range seances {
		if seances[i].ID == id {
			return &seances[i], i
		}
	}
	return nil, -1
}

// ---------------------------------------------------------------------
// Handlers : Prestations
// ---------------------------------------------------------------------

// GET /prestations - affichage des prestations
func getPrestations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prestations)
}

// POST /prestations - création d'un soin
func creerPrestation(w http.ResponseWriter, r *http.Request) {
	var nouvelle Prestation
	err := json.NewDecoder(r.Body).Decode(&nouvelle)
	if err != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}

	if nouvelle.Nom == "" {
		http.Error(w, "le nom de la prestation est obligatoire", http.StatusBadRequest)
		return
	}
	if nouvelle.DureeMinutes <= 0 {
		http.Error(w, "la durée doit être positive", http.StatusBadRequest)
		return
	}
	if nouvelle.Prix < 0 {
		http.Error(w, "le prix ne peut pas être négatif", http.StatusBadRequest)
		return
	}

	nouvelle.ID = prochainPrestationID
	prochainPrestationID++
	prestations = append(prestations, nouvelle)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(nouvelle)
}

// PUT /prestations/{id} - modification d'une prestation
func mettreAJourPrestation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	prestation, _ := trouverPrestation(id)
	if prestation == nil {
		http.Error(w, `{"erreur":"prestation introuvable"}`, http.StatusNotFound)
		return
	}

	var maj Prestation
	err = json.NewDecoder(r.Body).Decode(&maj)
	if err != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}
	if maj.Nom == "" {
		http.Error(w, "le nom de la prestation est obligatoire", http.StatusBadRequest)
		return
	}
	if maj.DureeMinutes <= 0 {
		http.Error(w, "la durée doit être positive", http.StatusBadRequest)
		return
	}
	if maj.Prix < 0 {
		http.Error(w, "le prix ne peut pas être négatif", http.StatusBadRequest)
		return
	}

	prestation.Nom = maj.Nom
	prestation.DureeMinutes = maj.DureeMinutes
	prestation.Prix = maj.Prix

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prestation)
}

// ---------------------------------------------------------------------
// Handlers : Séances
// ---------------------------------------------------------------------

type SeanceAvecDispo struct {
	Seance
	PlacesRestantes int `json:"placesRestantes"`
}

type SeanceDetail struct {
	Seance
	PlacesRestantes int           `json:"placesRestantes"`
	Reservations    []Reservation `json:"reservations"`
}

// GET /seances - affichage de toutes les séances (réservées ou pas)
func getSeances(w http.ResponseWriter, r *http.Request) {
	resultat := make([]SeanceAvecDispo, 0, len(seances))
	for _, s := range seances {
		resultat = append(resultat, SeanceAvecDispo{Seance: s, PlacesRestantes: placesRestantes(s)})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resultat)
}

// GET /seances/disponibles?prestation_id=X - séances dispos pour une prestation
func getSeancesDisponibles(w http.ResponseWriter, r *http.Request) {
	prestationIDParam := r.URL.Query().Get("prestation_id")
	if prestationIDParam == "" {
		http.Error(w, "le paramètre prestation_id est obligatoire", http.StatusBadRequest)
		return
	}
	prestationID, err := strconv.Atoi(prestationIDParam)
	if err != nil {
		http.Error(w, "prestation_id invalide", http.StatusBadRequest)
		return
	}

	resultat := make([]SeanceAvecDispo, 0)
	for _, s := range seances {
		if s.PrestationID != prestationID {
			continue
		}
		restantes := placesRestantes(s)
		if restantes > 0 {
			resultat = append(resultat, SeanceAvecDispo{Seance: s, PlacesRestantes: restantes})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resultat)
}

// GET /seances/{id} - détail d'une séance, avec ses réservations
func getSeanceByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	seance, _ := trouverSeance(id)
	if seance == nil {
		http.Error(w, `{"erreur":"séance introuvable"}`, http.StatusNotFound)
		return
	}

	reservationsSeance := make([]Reservation, 0)
	for _, resa := range reservations {
		if resa.SeanceID == seance.ID {
			reservationsSeance = append(reservationsSeance, resa)
		}
	}

	detail := SeanceDetail{
		Seance:          *seance,
		PlacesRestantes: placesRestantes(*seance),
		Reservations:    reservationsSeance,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(detail)
}

// POST /seances - création d'une séance
func creerSeance(w http.ResponseWriter, r *http.Request) {
	var nouvelle Seance
	err := json.NewDecoder(r.Body).Decode(&nouvelle)
	if err != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}

	prestation, _ := trouverPrestation(nouvelle.PrestationID)
	if prestation == nil {
		http.Error(w, "prestationId inconnu", http.StatusBadRequest)
		return
	}
	if nouvelle.Jour == "" || nouvelle.Heure == "" {
		http.Error(w, "le jour et l'heure sont obligatoires", http.StatusBadRequest)
		return
	}
	if nouvelle.CapaciteMax <= 0 {
		http.Error(w, "la capacité doit être positive", http.StatusBadRequest)
		return
	}

	nouvelle.ID = prochainSeanceID
	prochainSeanceID++
	seances = append(seances, nouvelle)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(nouvelle)
}

// PUT /seances/{id} - modification d'une séance (jour/heure/prestation/capacité)
func mettreAJourSeance(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	seance, _ := trouverSeance(id)
	if seance == nil {
		http.Error(w, `{"erreur":"séance introuvable"}`, http.StatusNotFound)
		return
	}

	var maj Seance
	err = json.NewDecoder(r.Body).Decode(&maj)
	if err != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}

	prestation, _ := trouverPrestation(maj.PrestationID)
	if prestation == nil {
		http.Error(w, "prestationId inconnu", http.StatusBadRequest)
		return
	}
	if maj.Jour == "" || maj.Heure == "" {
		http.Error(w, "le jour et l'heure sont obligatoires", http.StatusBadRequest)
		return
	}

	reservationsActuelles := seance.CapaciteMax - placesRestantes(*seance)
	if maj.CapaciteMax < reservationsActuelles {
		http.Error(w, "la capacité ne peut pas être inférieure au nombre de réservations déjà prises", http.StatusBadRequest)
		return
	}

	seance.PrestationID = maj.PrestationID
	seance.Jour = maj.Jour
	seance.Heure = maj.Heure
	seance.CapaciteMax = maj.CapaciteMax

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(seance)
}

// ---------------------------------------------------------------------
// Handlers : Réservations
// ---------------------------------------------------------------------

// GET /reservations - affichage des rdv
func getReservations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reservations)
}

// POST /reservations - réservation d'une séance
func creerReservation(w http.ResponseWriter, r *http.Request) {
	var nouvelle Reservation
	err := json.NewDecoder(r.Body).Decode(&nouvelle)
	if err != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}

	seance, _ := trouverSeance(nouvelle.SeanceID)
	if seance == nil {
		http.Error(w, `{"erreur":"séance introuvable"}`, http.StatusNotFound)
		return
	}
	if nouvelle.ClientNom == "" {
		http.Error(w, "le nom du client est obligatoire", http.StatusBadRequest)
		return
	}
	if !strings.Contains(nouvelle.ClientEmail, "@") {
		http.Error(w, "email invalide", http.StatusBadRequest)
		return
	}
	if placesRestantes(*seance) <= 0 {
		http.Error(w, `{"erreur":"séance complète"}`, http.StatusConflict)
		return
	}

	nouvelle.ID = prochainReservationID
	prochainReservationID++
	reservations = append(reservations, nouvelle)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(nouvelle)
}

// DELETE /reservations/{id} - annulation d'un rdv
func supprimerReservation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	for i, resa := range reservations {
		if resa.ID == id {
			reservations = append(reservations[:i], reservations[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, `{"erreur":"réservation introuvable"}`, http.StatusNotFound)
}

// ---------------------------------------------------------------------
// main
// ---------------------------------------------------------------------

func main() {
	mux := http.NewServeMux()

	// Prestations
	mux.HandleFunc("GET /prestations", getPrestations)
	mux.HandleFunc("POST /prestations", creerPrestation)
	mux.HandleFunc("PUT /prestations/{id}", mettreAJourPrestation)

	// Séances
	mux.HandleFunc("GET /seances", getSeances)
	mux.HandleFunc("GET /seances/disponibles", getSeancesDisponibles)
	mux.HandleFunc("POST /seances", creerSeance)
	mux.HandleFunc("PUT /seances/{id}", mettreAJourSeance)
	mux.HandleFunc("PUT /seances/{id}", mettreAJourSeance)

	// Réservations
	mux.HandleFunc("GET /reservations", getReservations)
	mux.HandleFunc("POST /reservations", creerReservation)
	mux.HandleFunc("DELETE /reservations/{id}", supprimerReservation)

	http.ListenAndServe(":8080", mux)
}

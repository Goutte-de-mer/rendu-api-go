package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestGetSeances vérifie que la liste des séances répond bien en 200.
func TestGetSeances(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/seances", nil)
	w := httptest.NewRecorder()
	getSeances(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("attendu 200, obtenu %d", w.Code)
	}
}

// TestGetSeanceByID_Existante vérifie le détail d'une séance qui existe.
func TestGetSeanceByID_Existante(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/seances/1", nil)
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()
	getSeanceByID(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("attendu 200, obtenu %d", w.Code)
	}
}

// TestGetSeanceByID_Inexistante vérifie qu'un ID absent renvoie bien un 404.
func TestGetSeanceByID_Inexistante(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/seances/9999", nil)
	req.SetPathValue("id", "9999")
	w := httptest.NewRecorder()
	getSeanceByID(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("attendu 404, obtenu %d", w.Code)
	}
}

// TestCreerReservation_Valide vérifie qu'une réservation valide renvoie 201.
func TestCreerReservation_Valide(t *testing.T) {
	corps := `{"seanceId":3,"clientNom":"Sarah","clientEmail":"sarah@mail.com"}`
	req := httptest.NewRequest(http.MethodPost, "/reservations", strings.NewReader(corps))
	w := httptest.NewRecorder()
	creerReservation(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("attendu 201, obtenu %d", w.Code)
	}
}

// TestCreerReservation_NomVide vérifie qu'un nom de client vide renvoie 400.
func TestCreerReservation_NomVide(t *testing.T) {
	corps := `{"seanceId":3,"clientNom":"","clientEmail":"sarah@mail.com"}`
	req := httptest.NewRequest(http.MethodPost, "/reservations", strings.NewReader(corps))
	w := httptest.NewRecorder()
	creerReservation(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("attendu 400, obtenu %d", w.Code)
	}
}

// TestCreerReservation_EmailInvalide vérifie qu'un email sans "@" renvoie 400.
func TestCreerReservation_EmailInvalide(t *testing.T) {
	corps := `{"seanceId":3,"clientNom":"Sarah","clientEmail":"pasunemail"}`
	req := httptest.NewRequest(http.MethodPost, "/reservations", strings.NewReader(corps))
	w := httptest.NewRecorder()
	creerReservation(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("attendu 400, obtenu %d", w.Code)
	}
}

// TestCreerReservation_SeanceComplete vérifie qu'une séance sans place libre
// renvoie 409. La séance 2 a une capacité de 1 : la première réservation la
// remplit, la seconde doit être refusée.
func TestCreerReservation_SeanceComplete(t *testing.T) {
	corps := `{"seanceId":2,"clientNom":"Client A","clientEmail":"a@mail.com"}`
	reqA := httptest.NewRequest(http.MethodPost, "/reservations", strings.NewReader(corps))
	wA := httptest.NewRecorder()
	creerReservation(wA, reqA)
	if wA.Code != http.StatusCreated {
		t.Fatalf("préparation du test : attendu 201 pour la 1ère réservation, obtenu %d", wA.Code)
	}

	corpsB := `{"seanceId":2,"clientNom":"Client B","clientEmail":"b@mail.com"}`
	reqB := httptest.NewRequest(http.MethodPost, "/reservations", strings.NewReader(corpsB))
	wB := httptest.NewRecorder()
	creerReservation(wB, reqB)

	if wB.Code != http.StatusConflict {
		t.Errorf("attendu 409 (séance complète), obtenu %d", wB.Code)
	}
}

// TestSupprimerReservation_Inexistante vérifie qu'annuler un rdv qui
// n'existe pas renvoie 404.
func TestSupprimerReservation_Inexistante(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/reservations/9999", nil)
	req.SetPathValue("id", "9999")
	w := httptest.NewRecorder()
	supprimerReservation(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("attendu 404, obtenu %d", w.Code)
	}
}

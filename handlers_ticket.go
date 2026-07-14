package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// allowedNextStatus encodes the required status flow:
//
//	open -> in_progress -> closed
//	closed cannot move back to open or in_progress
var allowedNextStatus = map[string][]string{
	StatusOpen:       {StatusInProgress},
	StatusInProgress: {StatusClosed},
	StatusClosed:     {}, // closed is terminal
}

func isValidStatus(s string) bool {
	return s == StatusOpen || s == StatusInProgress || s == StatusClosed
}

// POST /tickets
func (app *App) createTicket(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	ticket := Ticket{
		Title:       req.Title,
		Description: req.Description,
		Status:      StatusOpen,
		UserID:      userID,
	}

	if err := app.db.Create(&ticket).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create ticket")
		return
	}

	writeJSON(w, http.StatusCreated, ticket)
}

// GET /tickets  — only the caller's own tickets
func (app *App) listTickets(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var tickets []Ticket
	if err := app.db.Where("user_id = ?", userID).Find(&tickets).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch tickets")
		return
	}

	writeJSON(w, http.StatusOK, tickets)
}

// GET /tickets/{id} — only if it belongs to the caller
func (app *App) getTicketByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	ticket, err := app.loadOwnedTicket(w, r, userID)
	if err != nil {
		return // loadOwnedTicket already wrote the error response
	}

	writeJSON(w, http.StatusOK, ticket)
}

// PATCH /tickets/{id}/status — only if it belongs to the caller,
// and only if the transition is allowed by the status flow.
func (app *App) updateTicketStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	ticket, err := app.loadOwnedTicket(w, r, userID)
	if err != nil {
		return
	}

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !isValidStatus(req.Status) {
		writeError(w, http.StatusBadRequest, "status must be one of: open, in_progress, closed")
		return
	}

	if req.Status == ticket.Status {
		writeError(w, http.StatusBadRequest, "ticket is already in status "+req.Status)
		return
	}

	allowed := allowedNextStatus[ticket.Status]
	permitted := false
	for _, s := range allowed {
		if s == req.Status {
			permitted = true
			break
		}
	}
	if !permitted {
		writeError(w, http.StatusBadRequest, "cannot move ticket from "+ticket.Status+" to "+req.Status)
		return
	}

	ticket.Status = req.Status
	if err := app.db.Save(&ticket).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update ticket")
		return
	}

	writeJSON(w, http.StatusOK, ticket)
}

// loadOwnedTicket fetches the ticket named in the {id} route var and
// verifies it belongs to userID. On any failure it writes the appropriate
// HTTP response itself and returns a non-nil error so callers can just
// check the error and return.
func (app *App) loadOwnedTicket(w http.ResponseWriter, r *http.Request, userID uint) (Ticket, error) {
	idParam := mux.Vars(r)["id"]
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ticket id")
		return Ticket{}, err
	}

	var ticket Ticket
	if err := app.db.First(&ticket, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "ticket not found")
		} else {
			writeError(w, http.StatusInternalServerError, "database error")
		}
		return Ticket{}, err
	}

	// Ownership check: a user may only see/modify their own tickets.
	// We return 404 rather than 403 here so we don't leak the existence
	// of other users' ticket IDs.
	if ticket.UserID != userID {
		writeError(w, http.StatusNotFound, "ticket not found")
		return Ticket{}, errors.New("not owner")
	}

	return ticket, nil
}

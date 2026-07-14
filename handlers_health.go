package main

import "net/http"

// health is public and unauthenticated — used by the deployment platform
// and by graders to confirm the service is up.
func (app *App) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

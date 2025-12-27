package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/api/reqcontext"
	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/components/requests"
	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/components/schema"
	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/database"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	w.Header().Set("Content-Type", "application/json")

	var req requests.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.Name) < 1 || len(req.Name) > 16 {
		http.Error(w, "Invalid username length (must be 1-16 characters)", http.StatusBadRequest)
		return
	}

	user, err := rt.db.GetUserByName(req.Name)
	if errors.Is(err, database.ErrUserDoesNotExist) {
		newID, err := generateNewID()
		if err != nil {
			http.Error(w, "Failed to generate user ID", http.StatusInternalServerError)
			return
		}
		newUser := schema.User{ID: newID, Username: req.Name}
		if err := rt.db.CreateUser(&newUser); err != nil {
			http.Error(w, "Could not create user", http.StatusInternalServerError)
			return
		}
		user = &newUser
	} else if err != nil {
		ctx.Logger.WithError(err).Error("failed to get user by name")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	tokenString, err := createToken(user.ID)
	if err != nil {
		http.Error(w, "Failed to create token", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"identifier": tokenString,
		"id":         user.ID,
		"username":   user.Username,
		"photo": user.Photo,
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(response)
}

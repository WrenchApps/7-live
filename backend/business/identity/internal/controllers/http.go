package controllers

import (
	"encoding/json"
	"io"
	"net/http"
	"seven/identity/internal/domain"
	"seven/identity/internal/usecases/getprofile"
	"seven/identity/internal/usecases/login"
	"seven/identity/internal/usecases/logout"
	"seven/identity/internal/usecases/register"
	"seven/identity/internal/usecases/saveprofile"
	"seven/identity/internal/usecases/session"
)

type API struct {
	GetProfile  getprofile.Handler
	SaveProfile saveprofile.Handler
	Register    register.Handler
	Login       login.Handler
	Session     session.Handler
	Logout      logout.Handler
	Secure      bool
}
type credentials struct{ Email, Password, Confirmation string }

func (a API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	ctx := r.Context()
	cookie := &http.Cookie{Name: "seven_session", Path: "/api", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: a.Secure}
	var token string
	if c, err := r.Cookie(cookie.Name); err == nil {
		token = c.Value
	}
	var err error
	var result any = struct{}{}
	switch r.Method + " " + r.URL.Path {
	case "POST /register", "POST /login":
		var input credentials
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(&struct{}{}) != io.EOF {
			err = domain.Invalid
			break
		}
		if r.URL.Path == "/register" {
			err = a.Register.Execute(ctx, input.Email, input.Password, input.Confirmation)
		} else {
			cookie.Value, err = a.Login.Execute(ctx, input.Email, input.Password)
			if err == nil {
				http.SetCookie(w, cookie)
			}
		}
	case "GET /profile":
		result, err = a.GetProfile.Execute(ctx, token)
	case "PATCH /profile":
		var edit domain.ProfileEdit
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if dec.Decode(&edit) != nil || dec.Decode(&struct{}{}) != io.EOF {
			err = domain.Invalid
			break
		}
		result, err = a.SaveProfile.Execute(ctx, token, edit)
	case "GET /session":
		result, err = a.Session.Execute(ctx, token)
	case "POST /logout":
		err = a.Logout.Execute(ctx, token)
		if err == nil {
			cookie.MaxAge = -1
			http.SetCookie(w, cookie)
		}
	default:
		w.WriteHeader(404)
		return
	}
	switch err {
	case nil:
	case domain.Invalid:
		w.WriteHeader(400)
	case domain.Unauthorized:
		w.WriteHeader(401)
	default:
		w.WriteHeader(500)
	}
	if err != nil {
		result = struct{}{}
	}
	json.NewEncoder(w).Encode(result)
}

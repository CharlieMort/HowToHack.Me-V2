package web

import (
	"context"
	"net/http"
)

func AuthMiddleware(next http.Handler, redirect bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessionID, err := r.Cookie(SessionCookie)
		if err != nil {
			if redirect {
				Redirect(w, r, "/login")
				return
			} else {
				next.ServeHTTP(w, r)
				return
			}

		}

		session, err := GetSession(r.Context(), sessionID.Value)
		if err != nil {
			if redirect {
				Redirect(w, r, "/login")
				return
			} else {
				next.ServeHTTP(w, r)
				return
			}
		}

		ctx := context.WithValue(r.Context(), "user_id", session.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func Redirect(w http.ResponseWriter, r *http.Request, to string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", to)
		w.WriteHeader(http.StatusAccepted)
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

package web

import (
	"net/http"
	"time"

	"github.com/benjaminmaccini/go-vote/pkg/utils"
)

const voterCookieName = "voter_id"

func VoterCookieMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := r.Cookie(voterCookieName)
		if err != nil {
			http.SetCookie(w, &http.Cookie{
				Name:     voterCookieName,
				Value:    utils.GetStringUUIDv7(),
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Expires:  time.Now().Add(24 * time.Hour),
			})
			http.Redirect(w, r, r.URL.RequestURI(), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

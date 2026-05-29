package web

import (
	"net/http"
	"time"

	"example.com/cmd/database"
	"example.com/cmd/tools"
	"example.com/web/templates"
	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func FrontendHandlers(mux *http.ServeMux) {
	fs := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("GET /login", LoginPageHandler)
	mux.HandleFunc("POST /login", LoginHandler)
	mux.HandleFunc("POST /logout", LogoutHandler)
	mux.HandleFunc("GET /signup", SignUpPageHandler)
	mux.HandleFunc("POST /signup", SignUpHandler)

	mux.Handle("/dashboard", AuthMiddleware(http.HandlerFunc(DashboardPageHandler), true))
	mux.Handle("/", AuthMiddleware(templ.Handler(templates.Home()), false))
}

func LoginPageHandler(w http.ResponseWriter, r *http.Request) {
	templates.Login().Render(r.Context(), w)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	password := r.FormValue("password")
	remember := r.FormValue("remember")

	user, err := database.LoginUser(username, password)
	if err != nil {
		if err == pgx.ErrNoRows {
			templates.LoginForm("The Username "+username+" Does Not Exist").Render(r.Context(), w)
		} else {
			templates.LoginForm("Incorrect Password").Render(r.Context(), w)
		}
		return
	}

	session, err := CreateToken(r.Context(), user.ID, remember)
	tools.CheckNilError(err, "Failed to create session token")

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    session.ID,
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})
	Redirect(w, r, "/dashboard")
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	sessionID, err := r.Cookie(SessionCookie)
	if err == nil {
		DeleteSession(r.Context(), sessionID.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   SessionCookie,
		MaxAge: -1,
	})

	Redirect(w, r, "/login")
}

type SignUpState struct {
	Username string
	Email    string
	password string
}

var currentSignUps map[string]*SignUpState

func SignUpPageHandler(w http.ResponseWriter, r *http.Request) {
	if currentSignUps == nil {
		currentSignUps = make(map[string]*SignUpState)
	}

	signUpCookie, _ := generateToken()

	currentSignUps[signUpCookie] = &SignUpState{}

	http.SetCookie(w, &http.Cookie{
		Name:     "signup_cookie",
		Value:    signUpCookie,
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})
	templates.SignUp().Render(r.Context(), w)
}

func SignUpHandler(w http.ResponseWriter, r *http.Request) {
	signUpToken, err := r.Cookie("signup_cookie")
	tools.CheckNilError(err, "Failed to get sign up token")

	state := currentSignUps[signUpToken.Value]

	username := r.FormValue("username")
	if username != "" {
		if database.UserExistsCheck_Username(username) {
			templates.SignUp_Username("User Exists With That Username").Render(r.Context(), w)
			return
		} else {
			state.Username = username
			templates.SignUp_Email("").Render(r.Context(), w)
			return
		}
	}

	email := r.FormValue("email")
	if email != "" {
		emailConfirm := r.FormValue("email_confirm")
		if email != emailConfirm {
			templates.SignUp_Email("Emails Do Not Match").Render(r.Context(), w)
			return
		}
		if database.UserExistsCheck_Email(email) {
			templates.SignUp_Email("User Exists With That Email").Render(r.Context(), w)
			return
		} else {
			state.Email = email
			templates.SignUp_Password("").Render(r.Context(), w)
			return
		}
	}

	password := r.FormValue("password")
	if password != "" {
		passwordConfirm := r.FormValue("password_confirm")
		if password != passwordConfirm {
			templates.SignUp_Password("Passwords Do Not Match").Render(r.Context(), w)
			return
		}

		passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), 1)
		tools.CheckNilError(err, "Failed to hash password")

		database.SignUpUser(state.Username, state.Email, string(passwordHash))

		delete(currentSignUps, signUpToken.Value)
		http.SetCookie(w, &http.Cookie{
			Name:   "signup_token",
			MaxAge: -1,
		})

		Redirect(w, r, "/login")
		return
	}
}

func DashboardPageHandler(w http.ResponseWriter, r *http.Request) {
	templates.Dashboard().Render(r.Context(), w)
}

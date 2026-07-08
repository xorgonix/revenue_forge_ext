package main

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

const authCookieName = "pb_auth"

func setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400 * 30,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
	})
}

func requireAuth(e *core.RequestEvent) error {
	cookie, err := e.Request.Cookie(authCookieName)
	if err != nil || cookie.Value == "" {
		return e.Redirect(http.StatusSeeOther, "/login")
	}

	record, err := e.App.FindAuthRecordByToken(cookie.Value, core.TokenTypeAuth)
	if err != nil {
		clearAuthCookie(e.Response)
		return e.Redirect(http.StatusSeeOther, "/login")
	}

	e.Auth = record
	return e.Next()
}

func handleLoginPage(e *core.RequestEvent) error {
	errorMsg := ""
	switch e.Request.URL.Query().Get("error") {
	case "parse":
		errorMsg = "Invalid form submission."
	case "empty":
		errorMsg = "Email and password are required."
	case "invalid":
		errorMsg = "Invalid email or password."
	case "system":
		errorMsg = "System error. Please try again."
	case "email_exists":
		errorMsg = "An account with this email already exists."
	case "password_mismatch":
		errorMsg = "Passwords do not match."
	case "password_too_short":
		errorMsg = "Password must be at least 8 characters."
	}
	return renderTemplateData(e, map[string]any{
		"Error": errorMsg,
	}, "layout.html", "login.html")
}

func handleLoginPost(e *core.RequestEvent) error {
	if err := e.Request.ParseForm(); err != nil {
		return e.Redirect(http.StatusSeeOther, "/login?error=parse")
	}
	email := strings.TrimSpace(e.Request.FormValue("email"))
	password := e.Request.FormValue("password")

	if email == "" || password == "" {
		return e.Redirect(http.StatusSeeOther, "/login?error=empty")
	}

	record, err := e.App.FindAuthRecordByEmail("users", email)
	if err != nil {
		record, err = e.App.FindAuthRecordByEmail("_superusers", email)
		if err != nil {
			return e.Redirect(http.StatusSeeOther, "/login?error=invalid")
		}
	}

	if !record.ValidatePassword(password) {
		return e.Redirect(http.StatusSeeOther, "/login?error=invalid")
	}

	token, err := record.NewAuthToken()
	if err != nil {
		return e.Redirect(http.StatusSeeOther, "/login?error=system")
	}

	setAuthCookie(e.Response, token)

	return e.Redirect(http.StatusSeeOther, "/admin/projects")
}

func handleRegisterPage(e *core.RequestEvent) error {
	errorMsg := e.Request.URL.Query().Get("error")
	return renderTemplateData(e, map[string]any{
		"Error": errorMsg,
	}, "layout.html", "register.html")
}

func handleRegisterPost(e *core.RequestEvent) error {
	if err := e.Request.ParseForm(); err != nil {
		return e.Redirect(http.StatusSeeOther, "/register?error=parse")
	}

	email := strings.TrimSpace(e.Request.FormValue("email"))
	password := e.Request.FormValue("password")
	confirmPassword := e.Request.FormValue("password_confirm")
	name := strings.TrimSpace(e.Request.FormValue("name"))

	if email == "" || password == "" {
		return e.Redirect(http.StatusSeeOther, "/register?error=empty")
	}
	if password != confirmPassword {
		return e.Redirect(http.StatusSeeOther, "/register?error=password_mismatch")
	}
	if len(password) < 8 {
		return e.Redirect(http.StatusSeeOther, "/register?error=password_too_short")
	}

	existing, _ := e.App.FindAuthRecordByEmail("users", email)
	if existing != nil {
		return e.Redirect(http.StatusSeeOther, "/register?error=email_exists")
	}

	collection, err := e.App.FindCollectionByNameOrId("users")
	if err != nil {
		return e.Redirect(http.StatusSeeOther, "/register?error=system")
	}

	record := core.NewRecord(collection)
	record.SetEmail(email)
	record.SetPassword(password)
	if name != "" {
		record.Set("name", name)
	}
	record.SetVerified(false)

	if err := e.App.Save(record); err != nil {
		return e.Redirect(http.StatusSeeOther, "/register?error=system")
	}

	token, err := record.NewAuthToken()
	if err != nil {
		return e.Redirect(http.StatusSeeOther, "/login?error=system")
	}
	setAuthCookie(e.Response, token)

	return e.Redirect(http.StatusSeeOther, "/admin/projects")
}

func handleLogout(e *core.RequestEvent) error {
	clearAuthCookie(e.Response)
	return e.Redirect(http.StatusSeeOther, "/")
}

func handleOAuthInit(e *core.RequestEvent) error {
	provider := e.Request.PathValue("provider")
	if provider == "" {
		return e.Redirect(http.StatusSeeOther, "/login?error=system")
	}

	redirectURL := "http://" + e.Request.Host + "/admin/projects"
	oauthURL := "/api/collections/users/auth-with-oauth2/" + provider +
		"?redirectUrl=" + url.QueryEscape(redirectURL)

	return e.Redirect(http.StatusSeeOther, oauthURL)
}

package api

import (
	"log"
	"net/http"
)

type CreateUserOutput struct{}

func (a App) GetRegisterUser(res http.ResponseWriter, req *http.Request) {
	if err := a.UI.RenderPageTemplate(res, "register.html"); err != nil {
		log.Println(err)
		http.Error(res, "Failed to load template", http.StatusInternalServerError)
	}
}

func (a App) PostRegisterUser(res http.ResponseWriter, req *http.Request) {
	err := req.ParseForm()
	if err != nil {
		log.Println(err)
		http.Error(res, "Invalid form data", http.StatusBadRequest)
		return
	}
	u, err := a.Auth.CreateUserController(req.Context(), req.FormValue("email"), req.FormValue("name"), req.FormValue("password"))
	if err != nil {
		log.Println("%s", err)
		http.Error(res, "Problems creating user", http.StatusConflict)
		return
	}

	res.WriteHeader(http.StatusCreated)
	// should use template fragments instead of a full template for this.
	// what are the good practices to correclty style server response elements?
	_ = a.UI.RenderElementTemplate(res, "register_user.html", u)
}

func (a App) GetLogin(res http.ResponseWriter, req *http.Request) {
	if err := a.UI.RenderPageTemplate(res, "login.html"); err != nil {
		log.Println(err)
		http.Error(res, "Failed to load template", http.StatusInternalServerError)
	}
}

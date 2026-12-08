package api

import (
	"net/http"
	"performance_manager/src/controllers"
	"performance_manager/src/ui"
)

// making each rote a method under `App` is fine for small applications.
// Must separate into one handler struct per feature, each holding only the use cases
// it needs as the app increases.
type App struct {
	Auth controllers.AuthController
	UI   ui.UI
}

func NewApp(ui ui.UI, authC controllers.AuthController) App {
	return App{UI: ui, Auth: authC}
}

func (a App) NewAPI() *http.ServeMux {
	server := http.NewServeMux()

	server.HandleFunc("GET /register", a.GetRegisterUser)
	server.HandleFunc("POST /register", a.PostRegisterUser)
	server.HandleFunc("GET /login", a.GetLogin)

	//server.HandleFunc("/account-activation", func(res http.ResponseWriter, req *http.Request) {
	//	if err = pageTemplates["account_activation.html"].ExecuteTemplate(res, "index.html", nil); err != nil {
	//		log.Println(err)
	//		http.Error(res, "Failed to excute template", http.StatusInternalServerError)
	//	}
	//})

	//server.HandleFunc("/login", func(res http.ResponseWriter, req *http.Request) {
	//	if err = pageTemplates["login.html"].ExecuteTemplate(res, "index.html", nil); err != nil {
	//		log.Println(err)
	//		http.Error(res, "Failed to excute template", http.StatusInternalServerError)
	//	}
	//})

	//server.HandleFunc("/reset-password", func(res http.ResponseWriter, req *http.Request) {
	//	if err = pageTemplates["reset_password.html"].ExecuteTemplate(res, "index.html", nil); err != nil {
	//		log.Println(err)
	//		http.Error(res, "Failed to execute template", http.StatusInternalServerError)
	//	}
	//})

	//server.HandleFunc("/update-password", func(res http.ResponseWriter, req *http.Request) {
	//	if err = pageTemplates["update_password.html"].ExecuteTemplate(res, "index.html", nil); err != nil {
	//		log.Println(err)
	//		http.Error(res, "Failed to execute template", http.StatusInternalServerError)
	//	}
	//})

	server.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	return server
}

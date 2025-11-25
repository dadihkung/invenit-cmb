package controllers

import (
	"html/template"
	"net/http"
)

func DebugPage(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseFiles("templates/debug.html"))
	t.Execute(w, nil)
}
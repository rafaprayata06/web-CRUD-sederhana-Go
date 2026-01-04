package categorycontroller

import (
	"go-web-native/entities"
	"go-web-native/models/categorymodel"
	"html/template"
	"net/http"
	"strconv"
	"time"
)

func Index(w http.ResponseWriter, r *http.Request) {
	categories := categorymodel.GetAll()
	data := map[string]any{
		"categories": categories,
	}
	temp, err := template.ParseFiles("views/category/index.html")
	if err != nil {
		panic(err)
	}
	temp.Execute(w, data)
}
func Add(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		temp, err := template.ParseFiles("views/category/create.html")
		if err != nil {
			panic(err)
		}
		temp.Execute(w, nil)
	}
	if r.Method == "POST" {
		var category entities.Category
		category.Name = r.FormValue("name")
		category.CreatedAt = time.Now()
		category.UpdatedAt = time.Now()

		if ok := categorymodel.Create(category); !ok {
			temp, _ := template.ParseFiles("views/category/create.html")
			temp.Execute(w, nil)
		}
		http.Redirect(w, r, "/categories", http.StatusSeeOther)
	}
}
func Edit(w http.ResponseWriter, r *http.Request) {
// GET → tampilkan form edit
	if r.Method == "GET" {
		id := r.URL.Query().Get("id")

		category := categorymodel.GetById(id)

		data := map[string]any{
			"category": category,
		}

		temp, err := template.ParseFiles("views/category/edit.html")
		if err != nil {
			panic(err)
		}
		temp.Execute(w, data)
		return
	}

	// POST → update data
	if r.Method == "POST" {
		idStr := r.FormValue("id")

		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		var category entities.Category
		category.Id = uint(id)
		category.Name = r.FormValue("name")
		category.UpdatedAt = time.Now()

	if ok := categorymodel.Update(category); !ok {
	data := map[string]any{
		"category": category,
	}
	temp, _ := template.ParseFiles("views/category/edit.html")
	temp.Execute(w, data)
	return // ⬅️ INI WAJIB
}

http.Redirect(w, r, "/categories", http.StatusSeeOther)

	}
}
func Delete(w http.ResponseWriter, r *http.Request) {
	
	idStr := r.URL.Query().Get("id")

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if ok := categorymodel.Delete(uint(id)); !ok {
		http.Error(w, "Failed to delete data", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/categories", http.StatusSeeOther)
}

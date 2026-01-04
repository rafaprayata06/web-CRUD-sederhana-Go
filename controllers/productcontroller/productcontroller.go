package productcontroller

import (
	"go-web-native/entities"
	"go-web-native/models/categorymodel"
	"go-web-native/models/productmodel"
	"html/template"
	"net/http"
	"strconv"
	"time"
)

func Index(w http.ResponseWriter, r *http.Request) {
	products := productmodel.GetAll()
	data := map[string]any{
		"products": products,
	}
	temp, err := template.ParseFiles("views/product/index.html")
	if err != nil {
		panic(err)
	}
	temp.Execute(w, data)
}
func Detail(w http.ResponseWriter, r *http.Request) {
	// ambil id dari query parameter
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Redirect(w, r, "/product", http.StatusSeeOther)
		return
	}

	// ambil data product dari model
	product := productmodel.GetById(id)

	// parsing template
	tmpl, err := template.ParseFiles("views/product/detail.html")
	if err != nil {
		panic(err)
	}

	// kirim data ke template
	tmpl.Execute(w, product)
}

func Add(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		temp, err := template.ParseFiles("views/product/create.html")
		if err != nil {
			panic(err)
		}
		categories := categorymodel.GetAll()
		data := map[string]any{
			"categories": categories,
		}

		temp.Execute(w, data)
	}

	if r.Method == "POST" {

		var product entities.Product
		product.Name = r.FormValue("name")

		// konversi CategoryID dari form
		categoryID, _ := strconv.ParseUint(r.FormValue("category_id"), 10, 64)
		product.CategoryID = uint(categoryID)

		product.Stock, _ = strconv.ParseInt(r.FormValue("stock"), 10, 64)
		product.Description = r.FormValue("description")
		product.CreatedAt = time.Now()
		product.UpdatedAt = time.Now()

		if ok := productmodel.Create(product); !ok {
			temp, _ := template.ParseFiles("views/product/create.html")
			temp.Execute(w, nil)
			return
		}

		http.Redirect(w, r, "/product", http.StatusSeeOther)
	}
}

func Edit(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// Ambil ID dari query param
		id := r.URL.Query().Get("id")
		product := productmodel.GetById(id)

		// Ambil semua kategori untuk dropdown
		categories := categorymodel.GetAll()

		data := map[string]any{
			"product":    product,
			"categories": categories,
		}

		temp, err := template.ParseFiles("views/product/edit.html")
		if err != nil {
			panic(err)
		}
		temp.Execute(w, data)
		return
	}

	if r.Method == "POST" {
		// Ambil ID dari form
		idStr := r.FormValue("id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		var product entities.Product
		product.Id = uint(id)
		product.Name = r.FormValue("name")

		categoryID, _ := strconv.ParseUint(r.FormValue("category_id"), 10, 64)
		product.CategoryID = uint(categoryID)

		product.Stock, _ = strconv.ParseInt(r.FormValue("stock"), 10, 64)
		product.Description = r.FormValue("description")
		product.UpdatedAt = time.Now()

		if ok := productmodel.Update(product); !ok {
			// Jika gagal update, kembalikan ke form edit
			categories := categorymodel.GetAll()
			data := map[string]any{
				"product":    product,
				"categories": categories,
			}
			temp, _ := template.ParseFiles("views/product/edit.html")
			temp.Execute(w, data)
			return
		}

		// Redirect ke halaman list produk
		http.Redirect(w, r, "/product", http.StatusSeeOther)
	}
}

func Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if ok := productmodel.Delete(uint(id)); !ok {
		http.Error(w, "Failed to delete data", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/product", http.StatusSeeOther)
}

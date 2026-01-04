package routes

import (
	"go-web-native/controllers/categorycontroller"
	"go-web-native/controllers/homecontroller"
	"go-web-native/controllers/productcontroller"
	"net/http"
)

func WebRoutes() {

	//home
	http.HandleFunc("/", homecontroller.Welcome)
	//category
	http.HandleFunc("/categories", categorycontroller.Index)
	http.HandleFunc("/categories/add", categorycontroller.Add)
	http.HandleFunc("/categories/edit", categorycontroller.Edit)
	http.HandleFunc("/categories/delete",categorycontroller.Delete)

	//product
	http.HandleFunc("/product",productcontroller.Index)
	http.HandleFunc("/product/add",productcontroller.Add)
	http.HandleFunc("/product/detail",productcontroller.Detail)
	http.HandleFunc("/product/edit",productcontroller.Edit)
	http.HandleFunc("/product/delete",productcontroller.Delete)
}

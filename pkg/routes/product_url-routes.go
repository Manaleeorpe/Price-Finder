package routes

import (
	"price_finder/pkg/controllers"

	"github.com/gorilla/mux"
)

var RegisterProductUrlstoreRoutes = func(router *mux.Router) {

	router.HandleFunc("/productUrl", controllers.CheckProductPrice).Methods("POST")
	router.HandleFunc("/Compare/{ID}", controllers.ShowOtherSimilarProducts).Methods("GET")
	router.HandleFunc("/search", controllers.SearchHandler).Methods("GET")
	router.HandleFunc("/cache/stats", controllers.CacheStatsHandler).Methods("GET")
}

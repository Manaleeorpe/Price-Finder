package main

import (
	"log"
	"net/http"
	"os"
	"price_finder/pkg/config"
	"price_finder/pkg/models"
	"price_finder/pkg/routes"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {

	config.Connect()
	db := config.GetDB()

	db.AutoMigrate(
		&models.Product{},
		&models.Product_url{},
		&models.Prices{},
		&models.Dom_selectors{},
	)

	router := mux.NewRouter()
	routes.RegisterProductUrlstoreRoutes(router)

	c := cors.New(cors.Options{
		AllowOriginFunc: func(origin string) bool {
			switch origin {
			case "https://chatapp-frontend-production-ea8c.up.railway.app",
				"http://localhost:3000":
				return true
			default:
				return false
			}
		},
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization"},
	})

	handler := c.Handler(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on 0.0.0.0:%s...\n", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, handler))

	/*parameter := map[string]string{
		"engine":        "google",
		"location":      "India",
		"google_domain": "google.co.in",
		"hl":            "hi",
		"gl":            "in",
		"q":             "Apple Watch SE 3 GPS 44mm Midnight Aluminium Case with Midnight Sport Band - M/L",
	}

	search := g.NewGoogleSearch(parameter, "4b811da17ee94d5b659697ea46f64dc816c17f35d50d6386d2642a13253e2b63")
	results, _ := search.GetJSON()

	pretty, _ := json.MarshalIndent(results, "", "  ")
	fmt.Println(string(pretty))*/
}

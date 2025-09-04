package main

import (
	"log"

	"github.com/siddiq24/Day-Two-Intermediate/internal/configs"
	"github.com/siddiq24/Day-Two-Intermediate/internal/routers"
)

func main() {
	db, err := configs.InitDB()
	if err != nil {
		log.Fatal("Failed to connect DB: ", err)
	}
	defer db.Close()

	r := routers.SetupRouter(db)

	log.Println("Server running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server error: ", err)
	}
}

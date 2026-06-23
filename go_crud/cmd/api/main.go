// config -> db -> router -> run server
package main

import (
	"crud/internal/config"
	"crud/internal/db"
	"crud/internal/server"
	"fmt"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Config Error")
	}

	client, database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("DB Error: %v", err)
	}
	defer func() {
		if err := db.Disconnect(client); err != nil {
			log.Printf("Mongo Disconnect Error %v", err)
		}
	}()

	router := server.NewRouter(database)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	if err := router.Run(addr); err != nil {
		log.Fatalf("API Start Error")
	}

}

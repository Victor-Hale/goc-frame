package main

import (
	"goc/di"
	"log"
)

func main() {
	app, cleanUp, _ := di.InitializeApp()
	defer cleanUp()
	if err := app.Engine.Run(app.Infra.AppConfig.HttpPort); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

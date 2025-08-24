package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type Warehouse interface {
	Robots() []Robot
}

type Robot interface {
	EnqueueTask(commands string) (taskID string, position chan RobotState, err chan error)
	CancelTask(taskID string) error
	CurrentState() RobotState
}

type RobotState struct {
	X        uint `json:"x"`
	Y        uint `json:"y"`
	HasCrate bool `json:"hasCrate"`
}

// Constants
const (
	PORT = 5000
	WAREHOUSE_MIN_X = 0
	WAREHOUSE_MAX_X = 9
	WAREHOUSE_MIN_Y = 0
	WAREHOUSE_MAX_Y = 9
)

func main() {
	// Initialize a new Gorilla Mux router.
	router := mux.NewRouter()

	// Define a route for "/hello" and associate it with the helloHandler.
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello World!"))
    })

	// Start the HTTP server.
	fmt.Println(fmt.Sprintf("Server listening on :%d", PORT))
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", PORT), router))
}

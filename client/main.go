package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/gorilla/websocket"
)

type BidType string

const (
	Bidtype_Buy  BidType = "Buy"
	Bidtype_Sell BidType = "Sell"
)

type Order struct {
	ClientID string
	BidType  BidType
	Price    float64
}

func main() {
	// generate and push requests
	webSocketConnector()
	// udpConnector()
}

// func udpConnector() {
// 	cleintID := os.Getenv("CLIENT_ID")
// 	serverAddr, err := net.ResolveUDPAddr("udp", "sequencer:8080")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	conn, err := net.DialUDP("udp", nil, serverAddr)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer conn.Close()

// 	go func() {
// 		buffer := make([]byte, 4096)
// 		for {
// 			n, err := conn.Read(buffer)
// 			if err != nil {
// 				log.Println("Read error:", err)
// 				continue
// 			}

// 			fmt.Println(string(buffer[:n]))
// 		}
// 	}()

// 	for {
// 		order := generateRandomOrder(cleintID)

// 		jsonData, err := json.Marshal(order)
// 		if err != nil {
// 			log.Fatal("Data error:", err)
// 			return
// 		}

// 		if _, err := conn.Write(jsonData); err != nil {
// 			log.Fatal("Data error:", err)
// 			return
// 		}
// 	}

// }

func webSocketConnector() {
	wsUrl := os.Getenv("SEQUENCER_URL")
	cleintID := os.Getenv("CLIENT_ID")
	conn, _, err := websocket.DefaultDialer.Dial(wsUrl, nil)
	if err != nil {
		log.Fatal("Connection error:", err)
		return
	}

	defer conn.Close()

	go func() {
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				log.Fatal("Data error:", err)
				return
			}

			fmt.Println(string(data))
		}
	}()

	for {
		// timer := time.After(1 * time.Millisecond)

		// <-timer
		order := generateRandomOrder(cleintID)

		jsonData, err := json.Marshal(order)
		if err != nil {
			log.Fatal("Data error:", err)
			return
		}

		err = conn.WriteMessage(websocket.TextMessage, jsonData)
		if err != nil {
			log.Fatal("Data error:", err)
			return
		}

	}

}

func generateRandomOrder(clientID string) Order {
	return Order{
		BidType:  "Buy",
		Price:    100 + rand.Float64()*(200-100),
		ClientID: clientID,
	}
}

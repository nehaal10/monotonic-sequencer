package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/mustafaturan/monoton/v3"
	"github.com/mustafaturan/monoton/v3/sequencer"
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

type Sequencer struct {
	upgrader websocket.Upgrader
	idGen    monoton.Monoton
}

type NewOrder struct {
	Order
	Seq string
}

func (s *Sequencer) sequencer(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	for {
		// _, msg, err := conn.ReadMessage()
		// if err != nil {
		// 	log.Printf("Client disconnected: %v", err)
		// 	return
		// }

		// var order Order
		// if err := json.Unmarshal([]byte(msg), &order); err != nil {
		// 	log.Printf("Client disconnected: %v", err)
		// 	return
		// }

		// seq := &NewOrder{
		// 	Order: order,
		// 	Seq:   s.idGen.Next(),
		// }

		// jsonData, err := json.Marshal(seq)
		// if err != nil {
		// 	log.Printf("Client disconnected: %v", err)
		// 	return
		// }

		if err := conn.WriteMessage(websocket.TextMessage, []byte(s.idGen.Next())); err != nil {
			log.Printf("Client disconnected: %v", err)
			return
		}
	}
}

func main() {

	seq := &Sequencer{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for PoC
			},
		},
	}

	gen, err := monoton.New(sequencer.NewMillisecond(), 1, 0)
	if err != nil {
		log.Fatal("ListenAndServe error:", err)
		return
	}

	seq.idGen = gen

	http.HandleFunc("/ws", seq.sequencer)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("ListenAndServe error:", err)
		return
	}
}

// func main() {
// 	seq := &Sequencer{}

// 	addr := net.UDPAddr{
// 		Port: 8080,
// 		IP:   net.ParseIP("0.0.0.0"),
// 	}

// 	conn, err := net.ListenUDP("udp", &addr)
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer conn.Close()

// 	buffer := make([]byte, 4096)

// 	for {
// 		n, clientAddr, err := conn.ReadFromUDP(buffer)
// 		if err != nil {
// 			continue
// 		}

// 		num := atomic.AddInt64(&seq.Counter, 1)

// 		var order Order
// 		err = json.Unmarshal(buffer[:n], &order)
// 		if err != nil {
// 			log.Printf("Client disconnected: %v", err)
// 			return
// 		}

// 		seq := &NewOrder{
// 			Order: order,
// 			Seq:   num,
// 		}

// 		jsonData, err := json.Marshal(seq)
// 		if err != nil {
// 			log.Printf("Client disconnected: %v", err)
// 			return
// 		}

// 		if _, err = conn.WriteToUDP(jsonData, clientAddr); err != nil {
// 			log.Printf("Client disconnected: %v", err)
// 			return
// 		}
// 	}
// }

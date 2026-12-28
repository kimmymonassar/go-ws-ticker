package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"time"

	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
)

func getEnvVariable(key string) string {
	err := godotenv.Load(".env")

	// A missing .env file is fine: the variable may be set in the environment.
	if err != nil && !os.IsNotExist(err) {
		log.Fatalf("Could not load .env file: %v", err)
	}

	return os.Getenv(key)
}

type ResponseData struct {
	EventType string `json:"e"`
	EventTime int `json:"E"`
	Symbol string `json:"s"`
	AggregateTradeId int `json:"a"`
	Price string `json:"p"`
	Quantity string `json:"q"`
	FirstTradeId int `json:"f"`
	LastTradeId int `json:"l"`
	TradeTime int `json:"T"`
	IsBuyerMarketMaker bool `json:"m"`
	Ignore bool `json:"M"`
}

func parseJsonData(data []byte) {
	var responseData ResponseData
	if err := json.Unmarshal(data, &responseData); err != nil {
		log.Println("parse:", err)
		return
	}
	fmt.Printf("%+v\n", responseData)
}

func wsClient() {
	var addr = flag.String("addr", "stream.binance.com:9443", "wss URL:PORT")
	flag.Parse()
	log.SetFlags(0)

	u := url.URL{Scheme: "wss", Host: *addr, Path: "/ws/btcusdt@aggTrade"}
	addrGiven := false
	flag.Visit(func(f *flag.Flag) { addrGiven = addrGiven || f.Name == "addr" })
	if wsURL := getEnvVariable("WS_URL"); wsURL != "" && !addrGiven {
		parsed, err := url.Parse(wsURL)
		if err != nil || parsed.Host == "" {
			log.Fatalf("WS_URL %q is not a URL such as wss://stream.binance.com:9443", wsURL)
		}
		u.Scheme, u.Host = parsed.Scheme, parsed.Host
	}
	log.Printf("connecting to %s", u.String())

	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer c.Close()

	// Only from here on, so that Ctrl+C ends the program at once while it connects.
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				log.Println("read:", err)
				return
			}
			log.Printf("recv: %s", message)
			// parseJsonData(message)
		}
	}()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			log.Fatal("connection lost")
		case t := <-ticker.C:
			fmt.Printf("new tick: %s\n", t.String())
			if err != nil {
				log.Println("write:", err)
				return
			}
		case <-interrupt:
			log.Println("interrupt")

			// Cleanly close the connection by sending a close message and then
			// waiting (with timeout) for the server to close the connection.
			err := c.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			if err != nil {
				log.Println("write close:", err)
				return
			}
			select {
			case <-done:
			case <-time.After(time.Second):
			}
			return
		}
	}
}

func main() {
	API_KEY := getEnvVariable("API_KEY")

	fmt.Printf(API_KEY + "\n")
	wsClient();
}

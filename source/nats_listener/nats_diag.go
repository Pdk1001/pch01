package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	natsURL := flag.String("nats", "nats://10.109.10.8:4222", "NATS server URL")
	subject := flag.String("subject", "plc.PCH01", "NATS subject to subscribe to")
	maxMsgs := flag.Int("max", 5, "Maximum messages to print before exiting (0 = unlimited)")
	timeout := flag.Duration("timeout", 30*time.Second, "How long to wait for first message")
	flag.Parse()

	nc, err := nats.Connect(*natsURL,
		nats.Timeout(*timeout),
		nats.RetryOnFailedConnect(false),
	)
	if err != nil {
		log.Fatalf("Failed to connect to NATS at %s: %v", *natsURL, err)
	}
	defer nc.Close()
	log.Printf("Connected to NATS at %s", nc.ConnectedUrl())
	log.Printf("Subscribing to %s (max %d msgs, timeout %v)", *subject, *maxMsgs, *timeout)

	first := make(chan bool, 1)
	count := 0

	_, err = nc.Subscribe(*subject, func(msg *nats.Msg) {
		count++
		select {
		case first <- true:
		default:
		}

		fmt.Printf("\n--- Message %d on %s ---\n", count, msg.Subject)

		var pretty map[string]interface{}
		if err := json.Unmarshal(msg.Data, &pretty); err == nil {
			b, _ := json.MarshalIndent(pretty, "", "  ")
			fmt.Println(string(b))
		} else {
			fmt.Println(string(msg.Data))
		}

		if *maxMsgs > 0 && count >= *maxMsgs {
			nc.Close()
		}
	})
	if err != nil {
		log.Fatalf("Subscribe failed: %v", err)
	}

	// Wait for first message or timeout
	select {
	case <-first:
		log.Printf("Received first message; continuing to collect...")
	case <-time.After(*timeout):
		log.Printf("No messages received within %v", *timeout)
		nc.Close()
		return
	}

	// Wait for max messages or interrupt
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	fmt.Printf("\nTotal messages seen: %d\n", count)
}

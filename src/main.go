package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	drift "github.com/keypad/drift/src/drift"
)

func main() {
	if len(os.Args) < 4 {
		usage()
		os.Exit(1)
	}
	mode := os.Args[1]
	left := os.Args[2]
	right := os.Args[3]
	switch mode {
	case "scan":
		limit := 100
		if len(os.Args) > 4 {
			value, err := strconv.Atoi(os.Args[4])
			if err != nil {
				fmt.Fprintln(os.Stderr, "bad limit")
				os.Exit(1)
			}
			limit = value
		}
		item, err := drift.Scan(left, right, limit)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		fmt.Print(drift.View(item))
	case "list":
		limit := 100
		if len(os.Args) > 4 {
			value, err := strconv.Atoi(os.Args[4])
			if err != nil {
				fmt.Fprintln(os.Stderr, "bad limit")
				os.Exit(1)
			}
			limit = value
		}
		item, err := drift.Scan(left, right, limit)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		fmt.Print(drift.List(item))
	case "serve":
		addr := "127.0.0.1:4198"
		if len(os.Args) > 4 {
			addr = os.Args[4]
		}
		limit := 100
		if len(os.Args) > 5 {
			value, err := strconv.Atoi(os.Args[5])
			if err != nil {
				fmt.Fprintln(os.Stderr, "bad limit")
				os.Exit(1)
			}
			limit = value
		}
		if err := serve(left, right, addr, limit); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Println("drift scan <left> <right> [limit]")
	fmt.Println("drift list <left> <right> [limit]")
	fmt.Println("drift serve <left> <right> [addr] [limit]")
}

func serve(left string, right string, addr string, limit int) error {
	hand := drift.Handle(left, right, limit)
	body := &http.Server{Addr: addr, Handler: hand, ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	gone := make(chan error, 1)
	go func() {
		gone <- body.ListenAndServe()
	}()
	for {
		select {
		case <-ctx.Done():
			wait, done := context.WithTimeout(context.Background(), 5*time.Second)
			defer done()
			_ = body.Shutdown(wait)
			return nil
		case err := <-gone:
			if err == http.ErrServerClosed {
				return nil
			}
			return err
		}
	}
}

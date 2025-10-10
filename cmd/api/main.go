package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/plaid/plaid-go/v40/plaid"
	"github.com/rudra-rahul71/go-server/api"
)

func main() {

	fmt.Println(`
		███████╗   ██████╗     ███████╗ ███████╗ ███████╗ ██╗   ██╗ ███████╗ ███████╗    ██╗      ██╗ ██╗   ██╗ ███████╗
		██╔════╝  ██╔═══██╗    ██╔════╝ ██╔════╝ ██╔══██╗ ██║   ██║ ██╔════╝ ██╔══██╗    ██║      ██║ ██║   ██║ ██╔════╝
		██║  ███╗ ██║   ██║    ███████╗ █████╗   ██████╔╝ ██║   ██║ █████╗   ██████╔╝    ██║      ██║ ██║   ██║ █████╗  
		██║   ██║ ██║   ██║    ╚════██║ ██╔══╝   ██╔══██╗ ╚██╗ ██╔╝ ██╔══╝   ██╔══██╗    ██║      ██║ ╚██╗ ██╔╝ ██╔══╝  
		╚██████╔╝ ╚██████╔╝    ███████║ ███████╗ ██║  ██║  ╚████╔╝  ███████╗ ██║  ██║    ███████╗ ██║  ╚████╔╝  ███████╗ ██╗ ██╗ ██╗
		 ╚═════╝   ╚═════╝     ╚══════╝ ╚══════╝ ╚═╝  ╚═╝   ╚═══╝   ╚══════╝ ╚═╝  ╚═╝    ╚══════╝ ╚═╝   ╚═══╝   ╚══════╝ ╚═╝ ╚═╝ ╚═╝
	`)

	configuration := plaid.NewConfiguration()
	configuration.AddDefaultHeader("PLAID-CLIENT-ID", "")
	configuration.AddDefaultHeader("PLAID-SECRET", "")
	configuration.UseEnvironment(plaid.Sandbox)
	client := plaid.NewAPIClient(configuration)

	mux := http.NewServeMux()
	mux.HandleFunc("/init", api.CreateLinkToken(client))
	mux.HandleFunc("/create/{publicToken}", api.ExchangePublicToken(client))
	mux.HandleFunc("/balance/{accessToken}", api.GetAccountBalance(client))

	fmt.Println("Server listening on port: 8080")
	if err := http.ListenAndServe(":8080", loggingMiddleware(mux)); err != nil {
		fmt.Println("Server failed to start: " + err.Error() + "!")
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	// http.HandlerFunc is an adapter that lets us use an ordinary
	// function as an HTTP handler.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Record the start time of the request.
		start := time.Now()

		// Log the request details.
		log.Printf(
			"Incoming request -> Method: %s | Path: %s | From: %s",
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
		)

		// Call the next handler in the chain. This could be another
		// middleware or the final handler (our mux).
		next.ServeHTTP(w, r)

		// Log the completion of the request and how long it took.
		log.Printf(
			"Request completed in %v",
			time.Since(start),
		)
	})
}

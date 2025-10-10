package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/plaid/plaid-go/v40/plaid"
)

func CreateLinkToken(client *plaid.APIClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.Background()

		user := plaid.LinkTokenCreateRequestUser{
			ClientUserId: "USER_ID_FROM_YOUR_DB",
		}
		request := plaid.NewLinkTokenCreateRequest(
			"Plaid Test",
			"en",
			[]plaid.CountryCode{plaid.COUNTRYCODE_US},
		)
		request.SetUser(user)
		request.SetProducts([]plaid.Products{plaid.PRODUCTS_AUTH})
		request.SetLinkCustomizationName("default")
		resp, _, err := client.PlaidApi.LinkTokenCreate(ctx).LinkTokenCreateRequest(*request).Execute()

		if err != nil {
			var plaidErr plaid.GenericOpenAPIError
			// Use errors.As to check if the error is a Plaid API error
			if errors.As(err, &plaidErr) {
				// plaidErr.Body() is a []byte, so convert it to a string
				fmt.Println("Plaid API Error: " + string(plaidErr.Body()))
			} else {
				// This will catch other errors, like network issues
				fmt.Println("An unexpected error occurred: " + err.Error())
			}
			// It's good practice to also send an error back to the HTTP client
			http.Error(w, "Failed to create link token", http.StatusInternalServerError)
			return
		}

		err2 := json.NewEncoder(w).Encode(resp)
		if err2 != nil {
			// If there's an error encoding the JSON, send a server error.
			http.Error(w, "Error encoding JSON response", http.StatusInternalServerError)
		}
	}
}

func ExchangePublicToken(client *plaid.APIClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		publicToken := r.PathValue("publicToken")

		ctx := context.Background()

		request := plaid.NewItemPublicTokenExchangeRequest(publicToken)

		resp, _, err := client.PlaidApi.ItemPublicTokenExchange(ctx).ItemPublicTokenExchangeRequest(*request).Execute()

		if err != nil {
			http.Error(w, "Error exchanging token: "+err.Error(), http.StatusInternalServerError)
			return
		}

		err2 := json.NewEncoder(w).Encode(resp)
		if err2 != nil {
			// If there's an error encoding the JSON, send a server error.
			http.Error(w, "Error encoding JSON response", http.StatusInternalServerError)
		}
	}
}

func GetAccountBalance(client *plaid.APIClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accessToken := r.PathValue("accessToken")

		ctx := context.Background()

		request := plaid.NewAccountsBalanceGetRequest(accessToken)

		resp, _, err := client.PlaidApi.AccountsBalanceGet(ctx).AccountsBalanceGetRequest(*request).Execute()
		if err != nil {
			http.Error(w, "Failed to get account balance: "+err.Error(), http.StatusInternalServerError)
			return
		}

		err2 := json.NewEncoder(w).Encode(resp)
		if err2 != nil {
			http.Error(w, "Error encoding JSON response", http.StatusInternalServerError)
		}
	}
}

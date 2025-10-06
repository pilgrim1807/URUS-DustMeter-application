package client_test

import (
	"log"

	"urus.city/common/go/http/client"
)

func Example() {
	type authncaticationRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type authenticationResponse struct {
		Token string `json:"token"`
	}

	c := client.New().
		Base("https://some-api.endpoint.example.com").
		UserAgent("example-client/1.0")

	var resp authenticationResponse
	err := c.Post("/login").Do(authncaticationRequest{
		Email:    "tst-email@example.com",
		Password: "secret",
	}, resp, nil)
	if err != nil {
		log.Fatalf("authentication error: %s", err)
	}

	err = c.BearerAuth(resp.Token).Get("/list").Do(nil, nil, nil)
	if err != nil {
		log.Fatalf("listing error: %s", err)
	}
}

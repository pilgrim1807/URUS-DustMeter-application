package phabricator

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"

	"github.com/pkg/errors"
)

func setup() (*Client, *http.ServeMux, func()) {

	mux := http.NewServeMux()
	apiHandler := http.NewServeMux()
	apiHandler.Handle(baseURLPath, http.StripPrefix(baseURLPath[:len(baseURLPath)-1], mux))
	apiHandler.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		http.Error(w, "Client baseurl was not preserved", http.StatusInternalServerError)

	})

	server := httptest.NewServer(apiHandler)

	client, err := NewClient(server.URL, "testtoken")
	if err != nil {
		panic(err)
	}

	return client, mux, server.Close
}

func transResult(object string, trss ...string) *result {
	trs := []PHID{}
	for _, t := range trss {
		trs = append(trs, PHID{t})
	}

	return &result{
		Result: editorResult{
			Object:       PHID{object},
			Transactions: trs,
		},
	}
}

var emptyResult *result = &result{Result: ""}

func resultToResponse(w http.ResponseWriter, r *result) {
	b, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	fmt.Fprint(w, string(b))
}

func fromRequestBody(r *http.Request, v interface{}) error {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, v); err != nil {
		return errors.Wrapf(err, "failed to umarshall body: %s", string(body))
	}

	return nil
}

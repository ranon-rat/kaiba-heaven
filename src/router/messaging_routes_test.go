package router

import (
	"testing"

	"github.com/ranon-rat/kaiba-heaven/src/domain"
)

func TestMessagingRoutesAreRegistered(t *testing.T) {
	app := newApp(&domain.Repositories{})
	wanted := map[string]bool{
		"POST /channels/new":               false,
		"PUT /channels/update":             false,
		"PUT /users/key-info":              false,
		"POST /messages/new-message":       false,
		"POST /messages/cipherkey/new":     false,
		"GET /messages/cipherkeys/get-all": false,
		"GET /messages/dms-ws":             false,
	}
	for _, route := range app.GetRoutes() {
		key := route.Method + " " + route.Path
		if _, ok := wanted[key]; ok {
			wanted[key] = true
		}
	}
	for route, found := range wanted {
		if !found {
			t.Errorf("route %s is not registered", route)
		}
	}
}

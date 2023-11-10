package main

import (
	"net"
	"net/http"
	"os"
	"testing"
)

// This is a psuedo-test main, the actual

func TestMain(m *testing.M) {
	fixturePath := "fixtures/el9"

	listener, _ := net.Listen("tcp", ":9400")

	shutdownCh := make(chan struct{})
	server := &http.Server{}

	http.Handle(
		"/metrics",
		metricHandler(true, true, shutdownCh, fixturePath),
	)

	go func() {
		server.Serve(listener)
	}()

	<-shutdownCh
	os.Exit(m.Run())
}

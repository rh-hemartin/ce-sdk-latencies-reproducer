package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	ceOtelObs "github.com/cloudevents/sdk-go/observability/opentelemetry/v2/http"
	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/cloudevents/sdk-go/v2/protocol"
)

func main() {
	ceProtocol, err := ceOtelObs.NewObservedHTTP()
	if err != nil {
		panic(err.Error())
	}

	// using context.Background() because the context passed to this function does not get used
	ceHandler, err := cloudevents.NewHTTPReceiveHandler(context.Background(), ceProtocol, func(ctx context.Context, event cloudevents.Event) protocol.Result {
		return cloudevents.NewHTTPResult(http.StatusAccepted, "")
	})
	if err != nil {
		panic(err.Error())
	}

	slog.Info("Starting server...")
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		time.Sleep(2 * time.Second)
		ceHandler.ServeHTTP(w, r)
		end := time.Now()
		slog.Log(
			r.Context(),
			slog.LevelInfo,
			"Served request",
			"latency", end.Sub(start),
		)
	})

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	err = httpServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		slog.Error("an error occurred while running the server", "error", err)
		os.Exit(1)
	}
}

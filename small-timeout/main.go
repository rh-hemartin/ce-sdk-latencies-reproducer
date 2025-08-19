package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Cyprinus12138/otelgin"
	ceOtelObs "github.com/cloudevents/sdk-go/observability/opentelemetry/v2/http"
	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/cloudevents/sdk-go/v2/protocol"
	"github.com/gin-gonic/gin"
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
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(otelgin.Middleware("", otelgin.WithDisableGinErrorsOnMetrics(true)))
	router.Use(func(ctx *gin.Context) {
		start := time.Now()
		time.Sleep(300 * time.Millisecond)
		ctx.Next()
		end := time.Now()
		slog.Log(
			ctx.Request.Context(),
			slog.LevelInfo,
			"Served request",
			"latency", end.Sub(start),
		)
	})

	router.POST("/", func(ctx *gin.Context) {
		ceHandler.ServeHTTP(ctx.Writer, ctx.Request)
	})

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: router.Handler(),
	}

	err = httpServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		slog.Error("an error occurred while running the server", "error", err)
		os.Exit(1)
	}
}

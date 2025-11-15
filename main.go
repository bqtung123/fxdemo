package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func NewHTTPServer(lc fx.Lifecycle, mux *http.ServeMux, log *zap.Logger, testHandler *TestHandler) *http.Server {
	srv := &http.Server{Addr: ":8080", Handler: mux}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			ln, err := net.Listen("tcp", srv.Addr)
			if err != nil {
				return err
			}
			log.Info("Starting HTTP server", zap.String("addr", srv.Addr))
			go srv.Serve(ln)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})
	return srv
 }

func main() {
	fx.New(
		fx.WithLogger(func() fxevent.Logger {
			return &fxevent.ZapLogger{Logger: zap.NewExample()}
		}), 
		fx.Provide(
			NewHTTPServer, 
			NewServeMux, 
			fx.Annotate(NewEchoHandler, fx.As(new(Route)), fx.ResultTags(`group:"routes"`),), 
			fx.Annotate(
               NewHelloHandler,
               fx.As(new(Route)),
               fx.ResultTags(`group:"routes"`),
           ),
			zap.NewExample,
			NewTestHandler,
		),
		fx.Invoke(func(*http.Server) {}),
	).Run()
}


// EchoHandler is an http.Handler that copies its request body
// back to the response.
type EchoHandler struct {
	log *zap.Logger
 }

// NewEchoHandler builds a new EchoHandler.
func NewEchoHandler(log *zap.Logger) *EchoHandler {
	return &EchoHandler{log: log}
 }

// ServeHTTP handles an HTTP request to the /echo endpoint.
func (h *EchoHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
   if _, err := io.Copy(w, r.Body); err != nil {
	h.log.Warn("Failed to handle request", zap.Error(err))
   }
}

// NewServeMux builds a ServeMux that will route requests
// to all provided Route handlers.
func NewServeMux(params struct {
	fx.In
	Routes []Route `group:"routes"`
}) *http.ServeMux {
	mux := http.NewServeMux()
	for _, route := range params.Routes {
		mux.Handle(route.Pattern(), route)
	}
	return mux
}


 type Route interface {
	http.Handler
 
	// Pattern reports the path at which this is registered.
	Pattern() string
 }


 func (h *EchoHandler) Pattern() string {
	return "/echo"
 }


 // HelloHandler is an HTTP handler that
// prints a greeting to the user.
type HelloHandler struct {
	log *zap.Logger
 }
 
 // NewHelloHandler builds a new HelloHandler.
 func NewHelloHandler(log *zap.Logger) *HelloHandler {
	return &HelloHandler{log: log}
 }


 func (*HelloHandler) Pattern() string {
	return "/hello"
 }
 
 func (h *HelloHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error("Failed to read request", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
 
	if _, err := fmt.Fprintf(w, "Hello, %s\n", body); err != nil {
		h.log.Error("Failed to write response", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
 }

 type TestHandler struct {
	log *zap.Logger
 }

 func NewTestHandler(log *zap.Logger) *TestHandler {
	log.Info("NewTestHandler")
	return &TestHandler{log: log}
 }


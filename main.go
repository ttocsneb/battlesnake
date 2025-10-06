package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/fcgi"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type PanicMiddleware struct {
	http.Handler
}

func (self *PanicMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s\n%s", r, string(debug.Stack()))
			http.Error(w, "", http.StatusInternalServerError)
		}
	}()
	self.Handler.ServeHTTP(w, r)
}

func NewPanicMiddleware(h http.Handler) *PanicMiddleware {
	return &PanicMiddleware{
		Handler: h,
	}
}

func main() {
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.DebugLevel)

	r := mux.NewRouter()

	r.HandleFunc("/", HandleDetails)
	r.HandleFunc("/start/", HandleStart)
	r.HandleFunc("/move/", HandleMove)
	r.HandleFunc("/end/", HandleEnd)

	go PruneGamesProcess()

	if len(os.Args) < 2 {
		logrus.Infof("Listening on 80")
		err := http.ListenAndServe(":80", NewPanicMiddleware(r))
		if err != nil {
			panic(err)
		}
	}
	socket := os.Args[1]

	listener, err := net.Listen("unix", socket)
	if err != nil {
		fmt.Printf("Socket Error: %v\n", err)
		return
	}
	defer listener.Close()

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-c
		listener.Close()
		os.Exit(0)
	}()

	logrus.Infof("Listening on %s", socket)
	err = fcgi.Serve(listener, NewPanicMiddleware(r))
	if err != nil {
		if errors.Is(err, net.ErrClosed) {
			return
		}
		fmt.Printf("FCGI Error: %v\n", err)
		return
	}
}

func WriteResponse(w http.ResponseWriter, item any, debug string) {
	data, err := json.Marshal(item)
	if err != nil {
		if debug != "" {
			logrus.Errorf("%s: %v", debug, err)
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func ParseRequest(w http.ResponseWriter, r *http.Request, body any) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusForbidden)
		return false
	}

	err := json.NewDecoder(r.Body).Decode(body)
	if err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return false
	}

	return true
}

func HandleDetails(w http.ResponseWriter, r *http.Request) {
	details := Details{
		ApiVersion: "1",
		Author:     "ttocsneb",
		Color:      "#33cc33",
		Head:       "default",
		Tail:       "default",
		Version:    "0.1.0",
	}

	WriteResponse(w, details, "While handling details")
}

func HandleStart(w http.ResponseWriter, r *http.Request) {
	var move MoveRequest
	if !ParseRequest(w, r, &move) {
		return
	}
	logrus.Infof("[%s] New game", move.Game.Id)
	GetGame(&move)
}
func HandleEnd(w http.ResponseWriter, r *http.Request) {
	var move MoveRequest
	if !ParseRequest(w, r, &move) {
		return
	}
	logrus.Infof("[%s] Game over", move.Game.Id)
	EndGame(&move)
}

func HandleMove(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var move MoveRequest
	if !ParseRequest(w, r, &move) {
		return
	}

	// Setup a context with a deadline as close to the 500ms limit as possible
	// also taking into account an estimated round trip time
	game := GetGame(&move)
	game.Update(&move)
	logrus.Debugf("RTT: %v", float64(game.RoundTripTime())/float64(time.Millisecond))
	timeout := time.Duration(move.Game.Timeout-100) * time.Millisecond
	deadline := start.Add(timeout - game.RoundTripTime())
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	response, err := CalculateMove(ctx, move)
	now := time.Now()
	game.SetProcTime(now.Sub(start))
	if err != nil {
		if errors.Is(err, ctx.Err()) {
			logrus.Errorf("[%s] Move: Took too long", move.Game.Id)
			if response.Move == "" {
				http.Error(w, "Took too long", http.StatusRequestTimeout)
				return
			}
		} else {
			logrus.Errorf("[%s] Move: %v", move.Game.Id, err)
		}
		if response.Move == "" {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

	WriteResponse(w, response, fmt.Sprintf("[%s] Move", move.Game.Id))
}

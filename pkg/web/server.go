package web

import (
	"fmt"
	"net/http"
	"time"

	"git.sr.ht/~bmaccini/go-vote/pkg/db"
	"git.sr.ht/~bmaccini/go-vote/pkg/protocol"
	. "git.sr.ht/~bmaccini/go-vote/pkg/utils"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	Server    *http.Server
	Router    *chi.Mux
	Elections map[string]protocol.Protocol
	Queries   *db.Queries
}

func CreateNewServer(elections map[string]protocol.Protocol, port string, dbName string) *Server {
	s := &Server{
		Elections: elections,
		Queries:   db.InitDB(dbName),
	}
	s.Router = chi.NewRouter()
	server := http.Server{
		Addr:              port,
		ReadHeaderTimeout: 3 * time.Second,
		Handler:           s.Router,
	}
	s.Server = &server
	return s
}

// Given a port start a web server on the port
func Init(p string, elections map[string]protocol.Protocol, dbName string) error {
	s := CreateNewServer(elections, fmt.Sprintf(":%s", p), dbName)
	s.RegisterHandlers()

	// Launch the server on the specified port
	Logger.Info("Election server is live.", "port", p, "elections", elections)
	err := s.Server.ListenAndServe()
	if err != nil {
		return err
	}
	return nil
}

func (s *Server) RegisterHandlers() {
	base := "/"

	// Add middleware
	s.Router.Use(middleware.Logger)
	s.Router.Use(middleware.RequestID)
	s.Router.Use(middleware.RealIP)
	s.Router.Use(middleware.Heartbeat(base + "/healthcheck"))
	s.Router.Use(middleware.Recoverer)

	s.Router.Get("/{electionID}", s.GetElection)
	s.Router.Get("/elections", s.GetElection)
	s.Router.Get("/{electionID}/results", s.GetElectionResults)
	s.Router.Post("/{electionID}/vote", s.CastVote)
}

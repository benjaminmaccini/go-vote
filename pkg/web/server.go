package web

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/benjaminmaccini/go-vote/pkg/db"
	"github.com/benjaminmaccini/go-vote/pkg/protocol"
	"github.com/benjaminmaccini/go-vote/pkg/utils"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

//go:embed templates static
var webFS embed.FS

type Server struct {
	Server      *http.Server
	Router      *chi.Mux
	Elections   map[string]protocol.Protocol
	ElectionIDs []string
	Queries     *db.Queries
}

func CreateNewServer(elections map[string]protocol.Protocol, electionIDs []string, port string, dbName string) *Server {
	s := &Server{
		Elections:   elections,
		ElectionIDs: electionIDs,
		Queries:     db.InitDB(dbName),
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

func Init(p string, elections map[string]protocol.Protocol, electionIDs []string, dbName string) error {
	s := CreateNewServer(elections, electionIDs, fmt.Sprintf(":%s", p), dbName)
	s.RegisterHandlers()

	utils.Logger.Info("Election server is live.", "port", p, "elections", elections)
	err := s.Server.ListenAndServe()
	if err != nil {
		return err
	}
	return nil
}

func (s *Server) RegisterHandlers() {
	s.Router.Use(middleware.Logger)
	s.Router.Use(middleware.RequestID)
	s.Router.Use(middleware.RealIP)
	s.Router.Use(middleware.Heartbeat("/healthcheck"))
	s.Router.Use(middleware.Recoverer)

	// Static assets
	staticFS, _ := fs.Sub(webFS, "static")
	s.Router.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// UI routes (cookie middleware applied)
	s.Router.With(VoterCookieMiddleware).Get("/", s.GetHome)
	s.Router.With(VoterCookieMiddleware).Get("/vote/{electionId}", s.GetVote)
	s.Router.With(VoterCookieMiddleware).Post("/vote/{electionId}", s.PostVote)
	s.Router.With(VoterCookieMiddleware).Get("/results", s.GetResults)

	// JSON API routes (unchanged)
	s.Router.Get("/{electionID}", s.GetElection)
	s.Router.Get("/elections", s.GetElection)
	s.Router.Get("/{electionID}/results", s.GetElectionResults)
	s.Router.Post("/{electionID}/vote", s.CastVote)
}

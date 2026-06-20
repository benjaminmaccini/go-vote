package web

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/benjaminmaccini/go-vote/pkg/utils"
	"github.com/go-chi/chi"
)

func (s *Server) CastVote(w http.ResponseWriter, r *http.Request) {
	electionId := chi.URLParam(r, "electionId")
	election, exists := s.Elections[electionId]
	if !exists {
		utils.Logger.Error("Error fetching the election results. Election does not exist")
		w.WriteHeader(500)
	}

	var data VoteRequest
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		utils.Logger.Error("", err)
		w.WriteHeader(400)
		return
	}

	valid, err := election.ValidateVoter(data.Voter)
	if !valid && err != nil {
		utils.Logger.Error("Voter is ineligible", "req", data)
		w.WriteHeader(401)
		return
	}

	valid, err = election.ValidateVote(data.Votes)
	if !valid && err != nil {
		utils.Logger.Error("Invalid vote received", "req", data)
		w.WriteHeader(401)
		return
	}

	err = election.Cast(data.Votes)
	if err != nil {
		utils.Logger.Error("Error submitting the vote", "error", err)
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(200)
}

func (s *Server) GetElectionResults(w http.ResponseWriter, r *http.Request) {
	electionId := chi.URLParam(r, "electionId")
	election, exists := s.Elections[electionId]
	if !exists {
		utils.Logger.Error("Error fetching the election results. Election does not exist")
		w.WriteHeader(500)
	}
	results, err := election.Results()
	if err != nil {
		utils.Logger.Error("Error fetching the election results", "error", err)
		w.WriteHeader(500)
		return
	}

	err = json.NewEncoder(w).Encode(results)
	if err != nil {
		utils.Logger.Error("", err)
		utils.Logger.Error("Error getting election results")
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(200)
}

func (s *Server) GetElection(w http.ResponseWriter, r *http.Request) {
	electionId := chi.URLParam(r, "electionId")
	election, exists := s.Elections[electionId]
	if !exists {
		utils.Logger.Error("Error fetching the election results. Election does not exist")
		w.WriteHeader(500)
	}

	electionInfo, err := election.GetInfo()
	if err != nil {
		utils.Logger.Error("", err)
		utils.Logger.Error("Error getting election results")
		w.WriteHeader(500)
		return
	}

	err = json.NewEncoder(w).Encode(electionInfo)
	if err != nil {
		utils.Logger.Error("", err)
		utils.Logger.Error("Error getting election results")
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(200)
}

func (s *Server) GetCurrentElections(w http.ResponseWriter, r *http.Request) {
	_ = chi.URLParam(r, "electionId")
	var data GetCurrentElectionsRequest
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		utils.Logger.Error("", err)
		w.WriteHeader(400)
		return
	}

	electionIds, err := s.Queries.GetCurrentElections(context.Background())
	if err != nil {
		utils.Logger.Error("Error getting current elections", "error", err)
		w.WriteHeader(500)
		return
	}

	err = json.NewEncoder(w).Encode(electionIds)
	if err != nil {
		utils.Logger.Error("", err)
		utils.Logger.Error("Error getting current elections")
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(200)
}

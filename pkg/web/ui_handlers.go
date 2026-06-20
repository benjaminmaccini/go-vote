package web

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/benjaminmaccini/go-vote/pkg/db"
	"github.com/benjaminmaccini/go-vote/pkg/protocol"
	"github.com/benjaminmaccini/go-vote/pkg/utils"
	"github.com/go-chi/chi/v5"
)

type progressItem struct {
	Label string
	Class string
}

type votePageData struct {
	Info     protocol.ElectionInfo
	Progress []progressItem
	Error    string
}

type candidateScore struct {
	Name  string
	Score string
}

type electionResultData struct {
	ProtocolLabel string
	Candidates    []candidateScore
	Hint          string
}

type resultsPageData struct {
	Elections []electionResultData
}

func (s *Server) render(w http.ResponseWriter, page string, data any) {
	tmpl, err := template.New("base.html").ParseFS(webFS, "templates/base.html", "templates/"+page+".html")
	if err != nil {
		utils.Logger.Error("template parse error", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		utils.Logger.Error("template execute error", "error", err)
	}
}

func (s *Server) nextUnvotedElectionID(voterID string) string {
	for _, id := range s.ElectionIDs {
		_, err := s.Queries.GetVoterByIdIfVoted(context.Background(), db.GetVoterByIdIfVotedParams{
			ID:         voterID,
			ElectionID: id,
		})
		if err != nil {
			return id
		}
	}
	return ""
}

func (s *Server) buildProgress(voterID, currentElectionID string) []progressItem {
	items := make([]progressItem, len(s.ElectionIDs))
	for i, id := range s.ElectionIDs {
		label := strconv.Itoa(i + 1)
		if id == currentElectionID {
			items[i] = progressItem{Label: label, Class: "current"}
			continue
		}
		_, err := s.Queries.GetVoterByIdIfVoted(context.Background(), db.GetVoterByIdIfVotedParams{
			ID:         voterID,
			ElectionID: id,
		})
		if err == nil {
			items[i] = progressItem{Label: label, Class: "done"}
		} else {
			items[i] = progressItem{Label: label, Class: ""}
		}
	}
	return items
}

func (s *Server) GetHome(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(voterCookieName)
	if err != nil {
		http.Error(w, "missing voter cookie", http.StatusBadRequest)
		return
	}

	next := s.nextUnvotedElectionID(cookie.Value)
	if next == "" {
		http.Redirect(w, r, "/results", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/vote/"+next, http.StatusSeeOther)
}

func (s *Server) GetVote(w http.ResponseWriter, r *http.Request) {
	electionID := chi.URLParam(r, "electionId")
	election, exists := s.Elections[electionID]
	if !exists {
		http.Error(w, "election not found", http.StatusNotFound)
		return
	}

	cookie, err := r.Cookie(voterCookieName)
	if err != nil {
		http.Error(w, "missing voter cookie", http.StatusBadRequest)
		return
	}
	voterID := cookie.Value

	_, votedErr := s.Queries.GetVoterByIdIfVoted(context.Background(), db.GetVoterByIdIfVotedParams{
		ID:         voterID,
		ElectionID: electionID,
	})
	if votedErr == nil {
		next := s.nextUnvotedElectionID(voterID)
		if next == "" {
			http.Redirect(w, r, "/results", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/vote/"+next, http.StatusSeeOther)
		}
		return
	}

	info, err := election.GetInfo()
	if err != nil {
		utils.Logger.Error("GetInfo failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	s.render(w, "vote", votePageData{
		Info:     info,
		Progress: s.buildProgress(voterID, electionID),
	})
}

func (s *Server) PostVote(w http.ResponseWriter, r *http.Request) {
	electionID := chi.URLParam(r, "electionId")
	election, exists := s.Elections[electionID]
	if !exists {
		http.Error(w, "election not found", http.StatusNotFound)
		return
	}

	cookie, err := r.Cookie(voterCookieName)
	if err != nil {
		http.Error(w, "missing voter cookie", http.StatusBadRequest)
		return
	}
	voterID := cookie.Value

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	info, err := election.GetInfo()
	if err != nil {
		utils.Logger.Error("GetInfo failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	renderErr := func(msg string) {
		s.render(w, "vote", votePageData{
			Info:     info,
			Progress: s.buildProgress(voterID, electionID),
			Error:    msg,
		})
	}

	voter := protocol.Voter{ID: voterID}
	var votes []protocol.Vote

	switch info.Protocol {
	case "simpleMajority":
		candidateID := r.FormValue("candidate")
		if candidateID == "" {
			renderErr("Please select a candidate.")
			return
		}
		votes = []protocol.Vote{{
			ID:          utils.GetStringUUIDv7(),
			ElectionID:  electionID,
			CandidateID: candidateID,
			VoterID:     voterID,
		}}

	default: // rankedChoice, condorcet
		for _, c := range info.Candidates {
			rankStr := r.FormValue("rank_" + c.ID)
			if rankStr == "" {
				renderErr("Please rank all candidates.")
				return
			}
			rank, err := strconv.ParseInt(strings.TrimSpace(rankStr), 10, 64)
			if err != nil || rank < 1 {
				renderErr("Invalid rank value — use whole numbers starting at 1.")
				return
			}
			votes = append(votes, protocol.Vote{
				ID:          utils.GetStringUUIDv7(),
				ElectionID:  electionID,
				CandidateID: c.ID,
				VoterID:     voterID,
				Rank:        rank,
			})
		}
	}

	if _, err := election.ValidateVoter(voter); err != nil {
		renderErr("Voter validation failed.")
		return
	}

	if valid, err := election.ValidateVote(votes); !valid || err != nil {
		msg := "Invalid vote."
		if err != nil {
			msg = err.Error()
		}
		renderErr(msg)
		return
	}

	if err := election.Cast(votes); err != nil {
		utils.Logger.Error("Cast failed", "error", err)
		renderErr("Failed to record vote. Please try again.")
		return
	}

	next := s.nextUnvotedElectionID(voterID)
	if next == "" {
		http.Redirect(w, r, "/results", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/vote/"+next, http.StatusSeeOther)
	}
}

var protocolMeta = map[string]struct {
	label string
	hint  string
	asc   bool
}{
	"simpleMajority": {"Simple Majority", "Most votes wins.", false},
	"rankedChoice":   {"Ranked Choice", "Lower score ranks higher.", true},
	"condorcet":      {"Condorcet", "Pairwise majority winner (Minimax).", false},
}

func (s *Server) GetResults(w http.ResponseWriter, r *http.Request) {
	var elections []electionResultData

	for _, id := range s.ElectionIDs {
		election, exists := s.Elections[id]
		if !exists {
			continue
		}

		info, err := election.GetInfo()
		if err != nil {
			utils.Logger.Error("GetInfo failed", "error", err)
			continue
		}

		scores, err := election.Results()
		if err != nil {
			utils.Logger.Error("Results failed", "error", err)
			continue
		}

		meta, ok := protocolMeta[info.Protocol]
		if !ok {
			meta = protocolMeta["simpleMajority"]
		}

		nameByID := make(map[string]string, len(info.Candidates))
		for _, c := range info.Candidates {
			nameByID[c.ID] = c.Name
			if _, exists := scores[c.ID]; !exists {
				scores[c.ID] = 0
			}
		}

		type scoredCandidate struct {
			id    string
			score float64
		}
		var ranked []scoredCandidate
		for cid, score := range scores {
			ranked = append(ranked, scoredCandidate{cid, score})
		}
		sort.Slice(ranked, func(i, j int) bool {
			if meta.asc {
				return ranked[i].score < ranked[j].score
			}
			return ranked[i].score > ranked[j].score
		})

		var candidates []candidateScore
		for _, rc := range ranked {
			name := nameByID[rc.id]
			if name == "" {
				name = rc.id
			}
			scoreStr := fmt.Sprintf("%.0f", rc.score)
			candidates = append(candidates, candidateScore{Name: name, Score: scoreStr})
		}

		elections = append(elections, electionResultData{
			ProtocolLabel: meta.label,
			Candidates:    candidates,
			Hint:          meta.hint,
		})
	}

	s.render(w, "results", resultsPageData{Elections: elections})
}

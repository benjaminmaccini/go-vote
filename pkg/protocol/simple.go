package protocol

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/benjaminmaccini/go-vote/pkg/db"
	"github.com/benjaminmaccini/go-vote/pkg/utils"
)

type SimpleMajority struct {
	Election
	*db.Queries
}

func (sm *SimpleMajority) Init(candidates []Candidate, queries *db.Queries) (string, error) {
	sm.Election = Election{
		ID:       utils.GetStringUUIDv7(),
		Name:     "Simple Majority",
		Protocol: "simpleMajority",
		Start:    time.Now(),
		End:      time.Now().AddDate(0, 1, 0),
	}
	sm.Queries = queries

	_, err := sm.Queries.CreateElection(context.Background(), db.CreateElectionParams{
		ID:       sm.Election.ID,
		Name:     sm.Election.Name,
		Protocol: sm.Protocol,
		Start:    sm.Start.Format(utils.DATETIME_FORMAT),
		End:      sm.End.Format(utils.DATETIME_FORMAT),
	})
	if err != nil {
		return "", err
	}

	for _, c := range candidates {
		_, err = sm.Queries.CreateCandidate(context.Background(), db.CreateCandidateParams{
			ID:         c.ID,
			Name:       c.Name,
			ElectionID: sql.NullString{String: sm.Election.ID, Valid: true},
		})
		if err != nil {
			return "", err
		}
	}

	return sm.ID, nil
}

func (sm *SimpleMajority) Cast(votes []Vote) error {
	vote := votes[0]
	_, err := sm.Queries.CreateVote(context.Background(), db.CreateVoteParams{
		ID:          vote.ID,
		CandidateID: vote.CandidateID,
		Rank:        sql.NullInt64{Int64: 1, Valid: true},
		Timestamp:   time.Now(),
		VoterID:     vote.VoterID,
		ElectionID:  sm.Election.ID,
	})
	if err != nil {
		return err
	}
	return nil
}

func (sm *SimpleMajority) Results() (map[string]float64, error) {
	votes := []db.Vote{}
	var offset int64 = 0
	for {
		vs, err := sm.Queries.ListVotesByElection(context.Background(), db.ListVotesByElectionParams{
			ElectionID: sm.Election.ID,
			Limit:      utils.PAGING_LIMIT,
			Offset:     offset,
		})
		if err != nil {
			return nil, fmt.Errorf("error listing votes: %w", err)
		}
		if len(vs) == 0 {
			break
		}
		votes = append(votes, vs...)
		offset += utils.PAGING_LIMIT
	}

	totals := make(map[string]float64)
	for _, vote := range votes {
		if _, exists := totals[vote.CandidateID]; !exists {
			totals[vote.CandidateID] = 0
		}
		totals[vote.CandidateID] += 1
	}
	return totals, nil
}

func (sm *SimpleMajority) GetID() string {
	return sm.Election.ID
}

func (sm *SimpleMajority) SetID(id string) {
	sm.Election.ID = id
}

func (sm *SimpleMajority) ValidateVote(votes []Vote) (bool, error) {
	if len(votes) != 1 {
		return false, fmt.Errorf("simple majority elections only accept single votes")
	}

	vote := votes[0]

	// Right Election
	if vote.ElectionID != sm.Election.ID {
		return false, fmt.Errorf("Vote election does not correspond to the current election")
	}

	// One person one vote
	_, err := sm.Queries.GetVoterByIdIfVoted(context.Background(), db.GetVoterByIdIfVotedParams{ID: vote.VoterID, ElectionID: vote.ElectionID})
	if err == nil {
		return false, fmt.Errorf("voter has already cast a vote")
	}
	if err != sql.ErrNoRows {
		return false, err
	}

	// Candidate must exist
	_, err = sm.Queries.GetCandidate(context.Background(), vote.CandidateID)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (sm *SimpleMajority) ValidateVoter(voter Voter) (bool, error) {
	return ValidateVoterExists(sm.Queries, voter)
}

func (sm *SimpleMajority) GetInfo() (ElectionInfo, error) {
	// Get the election
	election, err := sm.Queries.GetElection(context.Background(), sm.Election.ID)
	if err != nil {
		return ElectionInfo{}, err
	}

	// Get the candidates
	candidatesDb, err := sm.Queries.GetCandidatesByElection(context.Background(), sql.NullString{String: sm.Election.ID, Valid: true})
	if err != nil {
		return ElectionInfo{}, err
	}
	var candidates []Candidate
	for _, c := range candidatesDb {
		candidates = append(candidates, Candidate{
			ID:         c.ID,
			Name:       c.Name,
			ElectionID: c.ElectionID.String,
		})
	}

	start, err := time.Parse(utils.DATETIME_FORMAT, election.Start)
	if err != nil {
		return ElectionInfo{}, err
	}
	end, err := time.Parse(utils.DATETIME_FORMAT, election.End)
	if err != nil {
		return ElectionInfo{}, err
	}

	return ElectionInfo{
		ID:         election.ID,
		Name:       election.Name,
		Candidates: candidates,
		Protocol:   election.Protocol,
		Start:      start,
		End:        end,
	}, nil
}

package protocol

import (
	"time"

	"github.com/benjaminmaccini/go-vote/pkg/db"
)

type Candidate struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ElectionID string `json:"election_id,omitempty"`
}

type Election struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Protocol string    `json:"protocol"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
}

type ElectionInfo struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Candidates []Candidate `json:"candidates"`
	Protocol   string      `json:"protocol"`
	Start      time.Time   `json:"start"`
	End        time.Time   `json:"end"`
}

type ElectionResult struct {
	ID             string  `json:"id"`
	ElectionID     string  `json:"election_id,omitempty"`
	CandidateID    string  `json:"candidate_id,omitempty"`
	TotalVotes     int64   `json:"total_votes,omitempty"`
	VotePercentage float64 `json:"vote_percentage,omitempty"`
	Rank           int64   `json:"rank,omitempty"`
}

type Vote struct {
	ID          string `json:"id"`
	ElectionID  string `json:"election_id,omitempty"`
	CandidateID string `json:"candidate_id,omitempty"`
	VoterID     string `json:"voter_id,omitempty"`
	Rank        int64  `json:"rank,omitempty"`
}

type Voter struct {
	ID  string `json:"id"`
	Zip string `json:"zip,omitempty"`
}

var ProtocolCommandMap = map[string]Protocol{
	"simpleMajority": new(SimpleMajority),
	"rankedChoice":   new(RankedChoice),
	"condorcet":      new(Condorcet),
}

type Protocol interface {
	Init([]Candidate, *db.Queries) (string, error) // Initialize the election, return the id
	Cast([]Vote) error                             // Cast a list of votes
	GetID() string                                 // Get the ID
	SetID(string)                                  // Set the ID
	Results() (map[string]float64, error)          // Compute the candidate's totals
	ValidateVote([]Vote) (bool, error)             // Return if a cast vote is valid
	ValidateVoter(Voter) (bool, error)             // Return if a voter is eligible to vote
	GetInfo() (ElectionInfo, error)                // Get the election information including candidates and metadata
}

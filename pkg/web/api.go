package web

import (
	"time"

	"github.com/benjaminmaccini/go-vote/pkg/protocol"
)

type VoteRequest struct {
	Voter protocol.Voter  `json:"voter"`
	Votes []protocol.Vote `json:"votes"`
}

type VoteResponse struct{}

type ElectionResultsRequest struct {
	ElectionId string `json:"electionId"`
}

type ElectionResultsRepsonse struct {
	ElectionResults map[string]float64 `json:"results"`
}

type GetElectionRequest struct {
	ElectionId string `json:"electionId"`
}

type GetElectionResponse struct {
	ElectionId string               `json:"electionId"`
	Start      time.Time            `json:"start"`
	End        time.Time            `json:"end"`
	Name       string               `json:"name"`
	Protocol   protocol.Protocol    `json:"protocol"`
	Candidates []protocol.Candidate `json:"candidates"`
}

type GetCurrentElectionsRequest struct {
	ProtocolName string `json:"protocolName"`
}

type GetCurrentElectionsResponse struct {
	ElectionIds []string `json:"electionIds"`
}

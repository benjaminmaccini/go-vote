package protocol

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.sr.ht/~bmaccini/go-vote/pkg/db"
	"git.sr.ht/~bmaccini/go-vote/pkg/utils"
	. "git.sr.ht/~bmaccini/go-vote/pkg/utils"
)

type Condorcet struct {
	Election
	*db.Queries
}

func (c *Condorcet) Init(candidates []Candidate, queries *db.Queries) (string, error) {
	c.Election = Election{
		ID:       GetStringUUIDv7(),
		Name:     "Condorcet",
		Protocol: "condorcet",
		Start:    time.Now(),
		End:      time.Now().AddDate(0, 1, 0),
	}
	c.Queries = queries

	_, err := c.Queries.CreateElection(context.Background(), db.CreateElectionParams{
		ID:       c.Election.ID,
		Name:     c.Election.Name,
		Protocol: c.Protocol,
		Start:    c.Start.Format(utils.DATETIME_FORMAT),
		End:      c.End.Format(utils.DATETIME_FORMAT),
	})
	if err != nil {
		return "", err
	}

	for _, candidate := range candidates {
		_, err = c.Queries.CreateCandidate(context.Background(), db.CreateCandidateParams{
			ID:         candidate.ID,
			Name:       candidate.Name,
			ElectionID: sql.NullString{String: c.Election.ID, Valid: true},
		})
		if err != nil {
			return "", err
		}
	}

	return c.ID, nil
}

func (c *Condorcet) Cast(votes []Vote) error {
	for _, vote := range votes {
		_, err := c.Queries.CreateVote(context.Background(), db.CreateVoteParams{
			ID:          vote.ID,
			CandidateID: vote.CandidateID,
			Rank:        sql.NullInt64{Int64: vote.Rank, Valid: true},
			Timestamp:   time.Now(),
			VoterID:     vote.VoterID,
			ElectionID:  vote.ElectionID,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *Condorcet) GetID() string {
	return c.Election.ID
}

func (c *Condorcet) SetID(id string) {
	c.Election.ID = id
}

func (c *Condorcet) ValidateVote(votes []Vote) (bool, error) {
	// Create maps to track ranks, candidates, voterIDs
	rankMap := make(map[int64]bool)
	candidateMap := make(map[string]bool)
	voterIDs := []string{}

	// Check the number of votes matches the number of candidates
	candidates := []db.Candidate{}
	var offset int64 = 0
	for {
		cs, err := c.Queries.ListCandidates(context.Background(), db.ListCandidatesParams{
			Limit:  PAGING_LIMIT,
			Offset: offset,
		})
		if err != nil {
			return false, fmt.Errorf("error listing candidates: %w", err)
		}
		if len(cs) == 0 {
			break
		}
		candidates = append(candidates, cs...)
		offset += PAGING_LIMIT
	}
	if len(votes) != len(candidates) {
		return false, fmt.Errorf("Condorcet: number of votes does not match number of candidates")
	}

	for _, vote := range votes {
		// Check if the candidate has already been voted for
		if candidateMap[vote.CandidateID] {
			return false, fmt.Errorf("candidate %s received multiple votes", vote.CandidateID)
		}
		candidateMap[vote.CandidateID] = true

		// Check if the rank has already been used
		if rankMap[vote.Rank] {
			return false, fmt.Errorf("rank %d used multiple times", vote.Rank)
		}
		rankMap[vote.Rank] = true

		// Check if the rank is within the valid range
		if vote.Rank < 1 || vote.Rank > int64(len(votes)) {
			return false, fmt.Errorf("invalid rank %d", vote.Rank)
		}

		voterIDs = append(voterIDs, vote.VoterID)
	}

	// One person one vote
	// First check that all votes come from the same voter
	valid := utils.AllEqual[string](voterIDs)
	if !valid {
		return false, fmt.Errorf("all votes must come from the same voter")
	}

	// Next check to make sure the person hasn't voted previously
	_, err := c.Queries.GetVoterByIdIfVoted(context.Background(), db.GetVoterByIdIfVotedParams{
		ID:         votes[0].VoterID,
		ElectionID: votes[0].ElectionID,
	})
	if err == nil {
		return false, fmt.Errorf("voter has already cast a vote")
	}
	if err != sql.ErrNoRows {
		return false, err
	}
	return true, nil
}

func (c *Condorcet) ValidateVoter(voter Voter) (bool, error) {
	return ValidateVoterExists(c.Queries, voter)
}

func (c *Condorcet) GetInfo() (ElectionInfo, error) {
	// Get the election
	election, err := c.Queries.GetElection(context.Background(), c.Election.ID)
	if err != nil {
		return ElectionInfo{}, err
	}

	// Get the candidates
	candidatesDb, err := c.Queries.GetCandidatesByElection(context.Background(), sql.NullString{String: c.Election.ID, Valid: true})
	if err != nil {
		return ElectionInfo{}, err
	}
	var candidates []Candidate
	for _, candidate := range candidatesDb {
		candidates = append(candidates, Candidate{
			ID:         candidate.ID,
			Name:       candidate.Name,
			ElectionID: candidate.ElectionID.String,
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

func (c *Condorcet) Results() (map[string]float64, error) {
	// Fetch all votes from database
	votes := []db.Vote{}
	var offset int64 = 0
	for {
		vs, err := c.Queries.ListVotes(context.Background(), db.ListVotesParams{
			Limit:  PAGING_LIMIT,
			Offset: offset,
		})
		if err != nil {
			return nil, fmt.Errorf("error listing votes: %w", err)
		}
		if len(vs) == 0 {
			break
		}
		votes = append(votes, vs...)
		offset += PAGING_LIMIT
	}

	// Get all candidates
	candidatesDb := []db.Candidate{}
	offset = 0
	for {
		cs, err := c.Queries.ListCandidates(context.Background(), db.ListCandidatesParams{
			Limit:  PAGING_LIMIT,
			Offset: offset,
		})
		if err != nil {
			return nil, fmt.Errorf("error listing candidates: %w", err)
		}
		if len(cs) == 0 {
			break
		}
		candidatesDb = append(candidatesDb, cs...)
		offset += PAGING_LIMIT
	}

	// Build list of candidate IDs
	candidateIDs := []string{}
	for _, candidate := range candidatesDb {
		candidateIDs = append(candidateIDs, candidate.ID)
	}

	// Group votes by voter
	voterBallots := make(map[string][]db.Vote)
	for _, vote := range votes {
		voterBallots[vote.VoterID] = append(voterBallots[vote.VoterID], vote)
	}

	// Build pairwise comparison matrix
	// matrix[A][B] = number of voters who prefer A over B
	matrix := make(map[string]map[string]int)
	for _, candidateA := range candidateIDs {
		matrix[candidateA] = make(map[string]int)
		for _, candidateB := range candidateIDs {
			matrix[candidateA][candidateB] = 0
		}
	}

	// For each voter's ballot, extract pairwise preferences
	for _, ballot := range voterBallots {
		// Create a map of candidate to rank for this voter
		rankMap := make(map[string]int64)
		for _, vote := range ballot {
			rankMap[vote.CandidateID] = vote.Rank.Int64
		}

		// Compare each pair of candidates
		for _, candidateA := range candidateIDs {
			for _, candidateB := range candidateIDs {
				if candidateA != candidateB {
					// If A is ranked higher (lower rank number) than B, increment matrix[A][B]
					if rankMap[candidateA] < rankMap[candidateB] {
						matrix[candidateA][candidateB]++
					}
				}
			}
		}
	}

	// Check for Condorcet winner (beats all other candidates in pairwise comparisons)
	condorcetWinner := ""
	for _, candidateA := range candidateIDs {
		isWinner := true
		for _, candidateB := range candidateIDs {
			if candidateA != candidateB {
				// A must beat B (or tie based on total vote count)
				if matrix[candidateA][candidateB] < matrix[candidateB][candidateA] {
					isWinner = false
					break
				}
				// In case of tie, use total vote count
				if matrix[candidateA][candidateB] == matrix[candidateB][candidateA] {
					if matrix[candidateA][candidateB] > 0 {
						// This is a tie, not eligible to be clear Condorcet winner
						isWinner = false
						break
					}
				}
			}
		}
		if isWinner {
			condorcetWinner = candidateA
			break
		}
	}

	// If there's a clear Condorcet winner, return high scores
	if condorcetWinner != "" {
		results := make(map[string]float64)
		for _, candidateID := range candidateIDs {
			if candidateID == condorcetWinner {
				results[candidateID] = 0.0 // Winner has 0 worst defeat
			} else {
				// Calculate worst defeat for non-winners
				worstDefeat := 0
				for _, opponent := range candidateIDs {
					if opponent != candidateID {
						defeat := matrix[opponent][candidateID] - matrix[candidateID][opponent]
						if defeat > worstDefeat {
							worstDefeat = defeat
						}
					}
				}
				results[candidateID] = float64(-worstDefeat)
			}
		}
		return results, nil
	}

	// No clear Condorcet winner - apply Minimax tiebreaker
	// For each candidate, find their worst pairwise defeat
	results := make(map[string]float64)
	for _, candidateID := range candidateIDs {
		worstDefeat := 0
		for _, opponent := range candidateIDs {
			if opponent != candidateID {
				// Defeat margin is how many more voters preferred opponent over candidate
				defeat := matrix[opponent][candidateID] - matrix[candidateID][opponent]
				if defeat > worstDefeat {
					worstDefeat = defeat
				}
			}
		}
		// Use negative worst defeat (so -2 > -5, smaller defeat is better)
		results[candidateID] = float64(-worstDefeat)
	}

	return results, nil
}

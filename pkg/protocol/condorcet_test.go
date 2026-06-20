package protocol

import (
	"context"
	"testing"

	"github.com/benjaminmaccini/go-vote/pkg/db"
	. "github.com/benjaminmaccini/go-vote/pkg/utils"

	"github.com/stretchr/testify/assert"
)

// Happy path: Clear Condorcet winner exists
func TestCondorcetClearWinner(t *testing.T) {
	teardown := SetupTeardown(t)
	defer teardown(t)

	// Set up the election
	q := db.InitDB(TestDBPath)
	alice := Candidate{ID: GetStringUUIDv7(), Name: "alice"}
	bob := Candidate{ID: GetStringUUIDv7(), Name: "bob"}
	charlie := Candidate{ID: GetStringUUIDv7(), Name: "charlie"}
	candidates := []Candidate{alice, bob, charlie}

	election := new(Condorcet)
	_, err := election.Init(candidates, q)
	assert.Equal(t, err, nil, "")

	// Voter 1: Alice > Bob > Charlie
	voter1 := Voter{ID: GetStringUUIDv7()}
	q.CreateVoter(context.Background(), db.CreateVoterParams{ID: voter1.ID})
	err = election.Cast([]Vote{
		{
			ID:          GetStringUUIDv7(),
			CandidateID: alice.ID,
			VoterID:     voter1.ID,
			Rank:        1,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: bob.ID,
			VoterID:     voter1.ID,
			Rank:        2,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: charlie.ID,
			VoterID:     voter1.ID,
			Rank:        3,
			ElectionID:  election.ID,
		},
	})
	assert.Equal(t, err, nil, "")

	// Voter 2: Alice > Charlie > Bob
	voter2 := Voter{ID: GetStringUUIDv7()}
	q.CreateVoter(context.Background(), db.CreateVoterParams{ID: voter2.ID})
	err = election.Cast([]Vote{
		{
			ID:          GetStringUUIDv7(),
			CandidateID: alice.ID,
			VoterID:     voter2.ID,
			Rank:        1,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: charlie.ID,
			VoterID:     voter2.ID,
			Rank:        2,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: bob.ID,
			VoterID:     voter2.ID,
			Rank:        3,
			ElectionID:  election.ID,
		},
	})
	assert.Equal(t, err, nil, "")

	// Voter 3: Bob > Alice > Charlie
	voter3 := Voter{ID: GetStringUUIDv7()}
	q.CreateVoter(context.Background(), db.CreateVoterParams{ID: voter3.ID})
	err = election.Cast([]Vote{
		{
			ID:          GetStringUUIDv7(),
			CandidateID: bob.ID,
			VoterID:     voter3.ID,
			Rank:        1,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: alice.ID,
			VoterID:     voter3.ID,
			Rank:        2,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: charlie.ID,
			VoterID:     voter3.ID,
			Rank:        3,
			ElectionID:  election.ID,
		},
	})
	assert.Equal(t, err, nil, "")

	// Test Result()
	// Pairwise comparisons:
	// Alice vs Bob: 2 voters prefer Alice (voter1, voter2), 1 prefers Bob (voter3) → Alice wins
	// Alice vs Charlie: 3 voters prefer Alice (all) → Alice wins
	// Bob vs Charlie: 3 voters prefer Bob (all) → Bob wins
	// Alice is the Condorcet winner (beats both Bob and Charlie)
	results, err := election.Results()
	assert.Equal(t, err, nil, "")

	// Alice should have the best score (0.0 as Condorcet winner)
	assert.Equal(t, 0.0, results[alice.ID], "Alice should be Condorcet winner with score 0.0")

	// Bob and Charlie should have negative scores based on their worst defeats
	// Bob's worst defeat: Alice beats Bob by 1 (2-1), so worst defeat = -1
	// Charlie's worst defeat: Alice beats Charlie by 3 (3-0), so worst defeat = -3
	assert.Equal(t, -1.0, results[bob.ID], "Bob's worst defeat should be -1")
	assert.Equal(t, -3.0, results[charlie.ID], "Charlie's worst defeat should be -3")

	// Verify Alice has the highest (least negative) score
	assert.True(t, results[alice.ID] > results[bob.ID], "Alice should have higher score than Bob")
	assert.True(t, results[alice.ID] > results[charlie.ID], "Alice should have higher score than Charlie")
}

// Condorcet cycle: No clear winner, Minimax tiebreaker applied
func TestCondorcetCycle(t *testing.T) {
	teardown := SetupTeardown(t)
	defer teardown(t)

	// Set up the election
	q := db.InitDB(TestDBPath)
	alice := Candidate{ID: GetStringUUIDv7(), Name: "alice"}
	bob := Candidate{ID: GetStringUUIDv7(), Name: "bob"}
	charlie := Candidate{ID: GetStringUUIDv7(), Name: "charlie"}
	candidates := []Candidate{alice, bob, charlie}

	election := new(Condorcet)
	_, err := election.Init(candidates, q)
	assert.Equal(t, err, nil, "")

	// Create a Condorcet cycle (rock-paper-scissors):
	// Voter 1: Alice > Bob > Charlie
	voter1 := Voter{ID: GetStringUUIDv7()}
	q.CreateVoter(context.Background(), db.CreateVoterParams{ID: voter1.ID})
	err = election.Cast([]Vote{
		{
			ID:          GetStringUUIDv7(),
			CandidateID: alice.ID,
			VoterID:     voter1.ID,
			Rank:        1,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: bob.ID,
			VoterID:     voter1.ID,
			Rank:        2,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: charlie.ID,
			VoterID:     voter1.ID,
			Rank:        3,
			ElectionID:  election.ID,
		},
	})
	assert.Equal(t, err, nil, "")

	// Voter 2: Bob > Charlie > Alice
	voter2 := Voter{ID: GetStringUUIDv7()}
	q.CreateVoter(context.Background(), db.CreateVoterParams{ID: voter2.ID})
	err = election.Cast([]Vote{
		{
			ID:          GetStringUUIDv7(),
			CandidateID: bob.ID,
			VoterID:     voter2.ID,
			Rank:        1,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: charlie.ID,
			VoterID:     voter2.ID,
			Rank:        2,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: alice.ID,
			VoterID:     voter2.ID,
			Rank:        3,
			ElectionID:  election.ID,
		},
	})
	assert.Equal(t, err, nil, "")

	// Voter 3: Charlie > Alice > Bob
	voter3 := Voter{ID: GetStringUUIDv7()}
	q.CreateVoter(context.Background(), db.CreateVoterParams{ID: voter3.ID})
	err = election.Cast([]Vote{
		{
			ID:          GetStringUUIDv7(),
			CandidateID: charlie.ID,
			VoterID:     voter3.ID,
			Rank:        1,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: alice.ID,
			VoterID:     voter3.ID,
			Rank:        2,
			ElectionID:  election.ID,
		},
		{
			ID:          GetStringUUIDv7(),
			CandidateID: bob.ID,
			VoterID:     voter3.ID,
			Rank:        3,
			ElectionID:  election.ID,
		},
	})
	assert.Equal(t, err, nil, "")

	// Test Result()
	// Pairwise comparisons:
	// Alice vs Bob: 2 voters prefer Alice (voter1, voter3), 1 prefers Bob (voter2) → Alice wins 2-1
	// Bob vs Charlie: 2 voters prefer Bob (voter1, voter2), 1 prefers Charlie (voter3) → Bob wins 2-1
	// Charlie vs Alice: 2 voters prefer Charlie (voter2, voter3), 1 prefers Alice (voter1) → Charlie wins 2-1
	// This creates a cycle: Alice > Bob > Charlie > Alice
	// No Condorcet winner exists, so Minimax is applied
	//
	// Worst defeats:
	// Alice's worst defeat: Charlie beats Alice by 1 (2-1)
	// Bob's worst defeat: Alice beats Bob by 1 (2-1)
	// Charlie's worst defeat: Bob beats Charlie by 1 (2-1)
	// All have the same worst defeat margin of 1, so all should have score -1.0
	results, err := election.Results()
	assert.Equal(t, err, nil, "")

	// All candidates should have the same worst defeat
	assert.Equal(t, -1.0, results[alice.ID], "Alice's worst defeat should be -1")
	assert.Equal(t, -1.0, results[bob.ID], "Bob's worst defeat should be -1")
	assert.Equal(t, -1.0, results[charlie.ID], "Charlie's worst defeat should be -1")

	// Verify no candidate has a score of 0 (no Condorcet winner)
	assert.True(t, results[alice.ID] < 0, "Alice should not be Condorcet winner")
	assert.True(t, results[bob.ID] < 0, "Bob should not be Condorcet winner")
	assert.True(t, results[charlie.ID] < 0, "Charlie should not be Condorcet winner")
}

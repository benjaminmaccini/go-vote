package db

import "context"

type ListVotesByElectionParams struct {
	ElectionID string `json:"election_id"`
	Limit      int64  `json:"limit"`
	Offset     int64  `json:"offset"`
}

func (q *Queries) ListVotesByElection(ctx context.Context, arg ListVotesByElectionParams) ([]Vote, error) {
	const query = `SELECT id, election_id, candidate_id, rank, timestamp, voter_id, created, updated, deleted FROM vote WHERE election_id = ? ORDER BY rank ASC, timestamp DESC LIMIT ? OFFSET ?`
	rows, err := q.db.QueryContext(ctx, query, arg.ElectionID, arg.Limit, arg.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Vote
	for rows.Next() {
		var i Vote
		if err := rows.Scan(&i.ID, &i.ElectionID, &i.CandidateID, &i.Rank, &i.Timestamp, &i.VoterID, &i.Created, &i.Updated, &i.Deleted); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return items, rows.Err()
}

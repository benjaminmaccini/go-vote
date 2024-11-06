package cmd

import (
	"encoding/json"
	"errors"
	"fmt"

	"git.sr.ht/~bmaccini/go-vote/pkg/db"
	"git.sr.ht/~bmaccini/go-vote/pkg/protocol"
	. "git.sr.ht/~bmaccini/go-vote/pkg/utils"
	"git.sr.ht/~bmaccini/go-vote/pkg/web"

	"github.com/urfave/cli/v2"
)

var serveCmd = &cli.Command{
	Name:  "serve",
	Usage: "Start a server for a set of elections",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:     "elections",
			Usage:    "JSON string containing election configurations [{\"protocolName\": \"simpleMajority\", \"candidateNames\": [\"candidate1\", \"candidate2\",...]}]",
			Required: true,
		},
	},
	Action: func(ctx *cli.Context) error {
		// Read in the flag
		type ElectionDef struct {
			ProtocolName   string   `json:"protocolName"`
			CandidateNames []string `json:"candidateNames"`
		}
		var electionDefs []ElectionDef
		electionFlag := ctx.String("elections")
		Logger.Info("here", "electionFlag", electionFlag)
		err := json.Unmarshal([]byte(electionFlag), &electionDefs)
		if err != nil {
			Logger.Fatal("", err)
		}

		Logger.Info("election", "electionDefs", electionDefs)

		// Give access to the database for the election
		queries := db.InitDB(dbName)

		elections := make(map[string]protocol.Protocol)
		for _, electionDef := range electionDefs {
			if len(electionDef.CandidateNames) <= 1 {
				err = errors.New("Elections must have at least two candidates")
				Logger.Fatal("", err)
			}

			election, exists := protocol.ProtocolCommandMap[electionDef.ProtocolName]
			if !exists {
				err = fmt.Errorf("Protocol %s does not exist", electionDef.ProtocolName)
				Logger.Fatal("", err)
			}

			candidates := []protocol.Candidate{}
			for _, candidateName := range electionDef.CandidateNames {
				candidates = append(candidates, protocol.Candidate{ID: GetStringUUIDv7(), Name: candidateName})
			}

			id, err := election.Init(candidates, queries)
			if err != nil {
				Logger.Fatal("Failed to initialize election", "error", err.Error())
			}

			elections[id] = election
		}

		// Start the server
		err = web.Init(port, elections, dbName)
		return err
	},
}

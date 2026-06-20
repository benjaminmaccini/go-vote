package cmd

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/benjaminmaccini/go-vote/pkg/db"
	"github.com/benjaminmaccini/go-vote/pkg/protocol"
	"github.com/benjaminmaccini/go-vote/pkg/utils"
	"github.com/benjaminmaccini/go-vote/pkg/web"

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
		utils.Logger.Info("here", "electionFlag", electionFlag)
		err := json.Unmarshal([]byte(electionFlag), &electionDefs)
		if err != nil {
			utils.Logger.Fatal("", err)
		}

		utils.Logger.Info("election", "electionDefs", electionDefs)

		// Give access to the database for the election
		queries := db.InitDB(dbName)

		elections := make(map[string]protocol.Protocol)
		var electionIDs []string
		for _, electionDef := range electionDefs {
			if len(electionDef.CandidateNames) <= 1 {
				err = errors.New("elections must have at least two candidates")
				utils.Logger.Fatal("", err)
			}

			election, exists := protocol.ProtocolCommandMap[electionDef.ProtocolName]
			if !exists {
				err = fmt.Errorf("protocol %s does not exist", electionDef.ProtocolName)
				utils.Logger.Fatal("", err)
			}

			candidates := []protocol.Candidate{}
			for _, candidateName := range electionDef.CandidateNames {
				candidates = append(candidates, protocol.Candidate{ID: utils.GetStringUUIDv7(), Name: candidateName})
			}

			id, err := election.Init(candidates, queries)
			if err != nil {
				utils.Logger.Fatal("Failed to initialize election", "error", err.Error())
			}

			elections[id] = election
			electionIDs = append(electionIDs, id)
		}

		// Start the server
		err = web.Init(port, elections, electionIDs, dbName)
		return err
	},
}

import { useState } from "react";
import { Election, ElectionResult, Vote } from "../../types";
import { ElectionVotingMenu } from "./votingMenu";
import { ElectionResultsComponent } from "./results";
import { submitVote } from "../../services";

interface Props {
  election: Election;
  results: ElectionResult;
}

export const ElectionComponent = ({ election, results }: Props) => {
  const [view, setView] = useState<"election" | "results">("election");
  const [currentResults, setCurrentResults] = useState<ElectionResult>(results);
  const [vote, setVote] = useState<Vote | null>(null);
  return (
    <>
      {view === "election" && (
        <ElectionVotingMenu
          election={election}
          vote={async (v: Vote) => {
            const newResults = await submitVote(v);
            setCurrentResults(newResults);
            setVote(v);
            setView("results");
          }}
          showResults={(newResults) => {
            if (newResults) setCurrentResults(newResults);
            setView("results");
          }}
        />
      )}
      {view === "results" && (
        <ElectionResultsComponent
          results={currentResults}
          vote={vote}
          revote={() => {
            setVote(null);
            setView("election");
          }}
        />
      )}
    </>
  );
};

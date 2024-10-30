import { useCallback, useState } from "react";
import { Election, ElectionResult, Vote } from "../../../types";
import styles from "./index.module.css";
import { DndContext, DragEndEvent } from "@dnd-kit/core";
import { SortableContext } from "@dnd-kit/sortable";
import { Candidate } from "./candidate";

interface Props {
  election: Election;
  vote: (vote: Vote) => void;
  showResults: (results: ElectionResult | null) => void;
}

export const ElectionVotingMenu = ({ election, vote, showResults }: Props) => {
  const [currentVote, setCurrentVote] = useState<Vote>({
    candidateIds: election.candidates.map((c) => c.id),
  });
  const reorderCandidates = useCallback(
    (event: DragEndEvent) => {
      if (!event.over) return;
      if (event.active.id !== event.over.id) {
        const activeIndex = currentVote.candidateIds.indexOf(
          event.active.id.toString(),
        );
        const overIndex = currentVote.candidateIds.indexOf(
          event.over.id.toString(),
        );
        const newCandidateIds = [...currentVote.candidateIds];
        newCandidateIds.splice(activeIndex, 1);
        newCandidateIds.splice(overIndex, 0, event.active.id.toString());
        setCurrentVote({ candidateIds: newCandidateIds });
      }
    },
    [currentVote.candidateIds],
  );
  return (
    <div className={styles.container}>
      <h2 className={styles.header}>Set your ranking of candidates</h2>
      <p className={styles.text}>
        Candidates at the top are preferred over candidates at the bottom.
        <br />
        Drag and drop to reorder candidates.
      </p>
      <DndContext onDragEnd={reorderCandidates}>
        <ol className={styles.candidateList}>
          <SortableContext items={currentVote.candidateIds}>
            {currentVote.candidateIds.map((cid) => {
              const candidate = election.candidates.find((c) => c.id === cid);
              if (!candidate) return null;
              return (
                <Candidate
                  key={candidate.id}
                  id={candidate.id}
                  name={candidate.name}
                />
              );
            })}
          </SortableContext>
        </ol>
      </DndContext>
      <button
        className={styles.primaryAction}
        onClick={() => vote(currentVote)}
      >
        Submit vote
      </button>
      <button
        className={styles.secondaryAction}
        onClick={() => showResults(null)}
      >
        Show current results
      </button>
    </div>
  );
};

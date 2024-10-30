import ordinal from "ordinal";
import { ElectionResult, Vote } from "../../../types";
import styles from "./index.module.css";

interface Props {
  results: ElectionResult;
  vote: Vote | null;
  revote: () => void;
}

export const ElectionResultsComponent = ({ results, vote, revote }: Props) => {
  const winner = results.candidates.find((c) => c.id === results.winnerId);
  return (
    <div className={styles.container}>
      {vote && (
        <div className={`${styles.card} ${styles.verticalSpread}`}>
          <div>
            <h2 className={styles.header}>Here is your vote:</h2>
            <ol>
              {vote.candidateIds.map((cid, index) => (
                <li key={cid} className={styles.voteListing}>
                  {index + 1}:{" "}
                  {results.candidates.find((c) => c.id === cid)?.name}{" "}
                </li>
              ))}
            </ol>
          </div>
          <button className={styles.primaryAction} onClick={revote}>
            I want to change my vote
          </button>
        </div>
      )}
      <div className={styles.card}>
        <h2 className={styles.header}>
          The winner is: <b>{winner?.name}</b>
        </h2>
        {vote && (
          <p className={styles.text}>
            You placed this candidate{" "}
            <b className={styles.bold}>
              {ordinal(
                vote.candidateIds.findIndex((cid) => cid === winner?.id) + 1,
              )}
            </b>
          </p>
        )}
        <p className={styles.text}>
          Here are the votes each candidate received:
        </p>
        <table className={styles.results}>
          <thead className={styles.head}>
            <tr className={styles.row}>
              <th className={styles.cell}>Name</th>
              {results.candidates.map((_, index) => (
                <th key={index} className={styles.cell}>
                  {ordinal(index + 1)} place votes
                </th>
              ))}
            </tr>
          </thead>
          <tbody className={styles.body}>
            {results.candidates.map((candidate) => (
              <tr key={candidate.id} className={styles.row}>
                <td className={styles.cell}>{candidate.name}</td>
                {candidate.votes.map((numberOfVotes, index) => (
                  <td key={`${candidate.id}-${index}`} className={styles.cell}>
                    {numberOfVotes}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
        {!vote && (
          <button className={styles.primaryAction} onClick={revote}>
            I want to submit a vote
          </button>
        )}
      </div>
    </div>
  );
};

import { useEffect, useState } from "react";
import { getElection } from "./services";
import { Election, ElectionResult } from "./types/index";
import { ElectionComponent } from "./components/election";
import styles from "./app.module.css";

function App() {
  const [election, setElection] = useState<Election | null>(null);
  const [results, setResults] = useState<ElectionResult | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  useEffect(() => {
    getElection().then((response) => {
      setElection(response.election);
      setResults(response.results);
      setLoading(false);
    });
  }, []);
  return (
    <main className={styles.main}>
      <div className={styles.content}>
        <h1 className={styles.h1}>Ranked Choice Voting Simulator</h1>
        {loading && <div>Loading...</div>}
        {!loading && election && results && (
          <ElectionComponent election={election} results={results} />
        )}
        <h2 className={styles.h2}>How does Ranked Choice Voting work?</h2>
        <div className={styles.videoWrapper}>
          <iframe
            className={styles.video}
            src="https://www.youtube.com/embed/8Z2fRPRkWvY?si=8gpXB95rZ9BogMEW"
            title="YouTube video player"
            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
            referrerPolicy="strict-origin-when-cross-origin"
            allowFullScreen
          />
        </div>
      </div>
    </main>
  );
}

export default App;

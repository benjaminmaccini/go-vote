export interface Election {
  candidates: Candidate[];
}

export interface Vote {
  candidateIds: string[];
}

export interface Candidate {
  id: string;
  name: string;
  votes: number[];
}

export interface ElectionResult {
  winnerId: string;
  candidates: Candidate[];
}

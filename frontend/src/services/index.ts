import Cookie from "js-cookie";
import { v4 } from "uuid";
import { Election, ElectionResult, Vote } from "../types";

export const ping = async (): Promise<string> => {
  const response = await fetch(`${import.meta.env.VITE_API_URL}/ping`);
  return response.text();
};

export const getElection = async (): Promise<{
  election: Election;
  results: ElectionResult;
}> => {
  const response = await fetch(`${import.meta.env.VITE_API_URL}/election`);
  return response.json();
};

export const submitVote = async (vote: Vote): Promise<ElectionResult> => {
  const voterId = Cookie.get("voterId") || v4();
  Cookie.set("voterId", voterId);
  const response = await fetch(`${import.meta.env.VITE_API_URL}/vote`, {
    method: "POST",
    body: JSON.stringify({
      id: voterId,
      vote,
    }),
  });
  return response.json();
};

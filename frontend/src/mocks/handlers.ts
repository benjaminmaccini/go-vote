import { http, HttpResponse, PathParams } from "msw";
import { Election, ElectionResult, Vote } from "../types";
import { electionResults } from "./data";

const BASE_URL = import.meta.env.VITE_API_URL;

export const handlers = [
  http.get(`${BASE_URL}/ping`, () => {
    return HttpResponse.text("pong");
  }),
  http.get<PathParams, null, { election: Election; results: ElectionResult }>(
    `${BASE_URL}/election`,
    () => {
      return HttpResponse.json({
        election: {
          candidates: [
            {
              id: "hillary",
              name: "Hillary Clinton",
              votes: [5, 4, 3, 2, 1],
            },
            {
              id: "donald",
              name: "Donald Trump",
              votes: [1, 2, 3, 4, 5],
            },
            {
              id: "cornel",
              name: "Cornel West",
              votes: [3, 2, 1, 4, 5],
            },
            {
              id: "jill",
              name: "Jill Stein",
              votes: [2, 3, 1, 4, 5],
            },
            {
              id: "oliver",
              name: "Oliver Chase",
              votes: [1, 2, 3, 4, 5],
            },
          ],
        },
        results: electionResults,
      });
    },
  ),
  http.post<PathParams, { id: string; vote: Vote }, ElectionResult>(
    `${BASE_URL}/vote`,
    async ({ request }) => {
      const vote = await request.json();
      console.log("vote", vote);
      return HttpResponse.json(electionResults);
    },
  ),
];

import http from "k6/http";
import { check } from "k6";
import { SharedArray } from "k6/data";
import { Counter } from "k6/metrics";

const queries = new SharedArray("q", () =>
  open(__ENV.Q || "./queries_mix.txt")
    .split("\n")
    .filter(Boolean),
);
const hits = new Counter("cache_hits");
const partial = new Counter("partial_answers");
const fallbacks = new Counter("keyword_fallbacks");

export const options = {
  vus: Number(__ENV.VUS || 20),
  duration: __ENV.DUR || "10s",
  summaryTrendStats: ["avg", "med", "p(95)", "p(99)", "max"],
};

export default function () {
  const q = queries[Math.floor(Math.random() * queries.length)];
  const r = http.get("http://localhost:8080/search?q=" + encodeURIComponent(q));
  check(r, { "status 200": (x) => x.status === 200 });
  if (r.headers["X-Cache"] === "hit") {
    hits.add(1);
    return; // a hit has no shards header
  }
  if (r.json("ranking") === "keyword") fallbacks.add(1);
  const asked = Number(r.headers["X-Shards-Asked"] || 0);
  if (asked > 0 && r.json("shards_answered") !== asked) partial.add(1);
}

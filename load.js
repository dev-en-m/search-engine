import http from "k6/http";
import { check } from "k6";
import { Counter } from "k6/metrics";
import { SharedArray } from "k6/data";
const queries = new SharedArray("queries", () =>
  open("./queries.txt").trim().split("\n"),
);
const asked = new Counter("shards_asked");
export const options = {
  vus: 20,
  duration: "10s",
  summaryTrendStats: ["avg", "min", "med", "p(90)", "p(95)", "p(99)", "max"],
};
export default function () {
  const q = queries[Math.floor(Math.random() * queries.length)];
  const res = http.get(
    `http://localhost:8080/search?q=${encodeURIComponent(q)}`,
  );
  const n = Number(res.headers["X-Shards-Asked"] || 0);
  asked.add(n);
  check(res, {
    "status is 200": (r) => r.status === 200,
    "every asked shard answered": (r) => r.json("shards_answered") === n,
  });
}

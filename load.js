import http from 'k6/http';
import { check } from 'k6';
import { SharedArray } from 'k6/data';

// Read the query list ONE time, share it between all virtual users.
const queries = new SharedArray('queries', () =>
  open('./queries.txt').trim().split('\n'));

export const options = {
  vus: 20,          // 20 virtual users at the same time
  duration: '10s',
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export default function () {
  const q = queries[Math.floor(Math.random() * queries.length)];
  const res = http.get(`http://localhost:8080/search?q=${encodeURIComponent(q)}`);
   check(res, {
    'status is 200': (r) => r.status === 200,
    'all 8 shards answered': (r) => r.json('shards_answered') === 8,
  });
}
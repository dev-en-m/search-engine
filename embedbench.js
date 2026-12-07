import http from 'k6/http';

export const options = {
  vus: 20,
  duration: '10s',
  summaryTrendStats: ['avg', 'med', 'p(95)', 'p(99)'],
};

export default function () {
  http.post(
    'http://localhost:11434/api/embed',
    JSON.stringify({ model: 'all-minilm', input: 'automobile' }),
    { headers: { 'Content-Type': 'application/json' } }
  );
}
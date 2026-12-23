import http from 'k6/http';
import { check } from 'k6';

const targetVUs = Number(__ENV.VUS || 10);

export const options = {
  vus: targetVUs,
  duration: '15s',
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
};

export default function () {
  const res = http.get('http://127.0.0.1:8080/api/products');

  check(res, {
    '응답 성공(200)': (r) => r.status === 200,
  });
}

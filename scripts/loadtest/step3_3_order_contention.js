import http from 'k6/http';
import { check } from 'k6';
import { Counter } from 'k6/metrics';
import { SharedArray } from 'k6/data';
import exec from 'k6/execution';

const BASE_URL = 'http://127.0.0.1:8080';
const PRODUCT_CODE = 'WORD-STD';

const createdCount = new Counter('order_201_created');
const outOfStockCount = new Counter('order_409_conflict');
const otherErrorCount = new Counter('order_other_error');

const users = new SharedArray('loadtest_users', function () {
  return JSON.parse(open('./users_200.json'));
});

export const options = {
  scenarios: {
    limited_stock_rush: {
      executor: 'per-vu-iterations',
      vus: 200,
      iterations: 1,
      maxDuration: '30s',
    },
  },
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
};

export default function () {
  const user = users[exec.vu.idInTest - 1];
  const idemKey = `loadtest-order-${user.username}-${Date.now()}`;

  const res = http.post(
    `${BASE_URL}/api/orders`,
    JSON.stringify({ product_code: PRODUCT_CODE }),
    {
      headers: {
        'Content-Type': 'application/json',
        Cookie: user.cookie,
        'Idempotency-Key': idemKey,
      },
    }
  );

  if (res.status === 201) {
    createdCount.add(1);
  } else if (res.status === 409) {
    outOfStockCount.add(1);
  } else {
    otherErrorCount.add(1);
    console.log(`[예외 응답] user=${user.username} status=${res.status} body=${res.body}`);
  }

  check(res, {
    '구매 성공(201) 또는 품절 차단(409)': (r) => r.status === 201 || r.status === 409,
  });
}

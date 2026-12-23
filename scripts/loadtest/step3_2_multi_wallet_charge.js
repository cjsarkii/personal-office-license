import http from 'k6/http';
import { check } from 'k6';
import { SharedArray } from 'k6/data';
import exec from 'k6/execution';

const BASE_URL = 'http://127.0.0.1:8080';

const users = new SharedArray('loadtest_users', function () {
  return JSON.parse(open('./users_200.json'));
});

export const options = {
  scenarios: {
    multi_wallet_charge: {
      executor: 'shared-iterations',
      vus: 50,
      iterations: 10000,
      maxDuration: '60s',
    },
  },
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
};

export default function () {
  const user = users[exec.scenario.iterationInTest % users.length];

  const res = http.post(
    `${BASE_URL}/api/wallet/charge`,
    JSON.stringify({ amount: 1000 }),
    {
      headers: {
        'Content-Type': 'application/json',
        Cookie: user.cookie,
      },
    }
  );

  check(res, {
    '다중 계정 충전 성공(200)': (r) => r.status === 200,
  });
}

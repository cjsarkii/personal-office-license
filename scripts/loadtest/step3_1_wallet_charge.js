import http from 'k6/http';
import { check } from 'k6';

const BASE_URL = 'http://127.0.0.1:8080';
const USERNAME = __ENV.TEST_USER || 'test9999';
const PASSWORD = __ENV.TEST_PASS || '';

export const options = {
  scenarios: {
    wallet_charge_contention: {
      executor: 'shared-iterations',
      vus: 50,
      iterations: 1000,
      maxDuration: '30s',
    },
  },
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
};

export function setup() {
  if (!PASSWORD) {
    throw new Error('TEST_PASS 환경변수에 테스트 계정 비밀번호를 입력해 주세요.');
  }

  const loginRes = http.post(
    `${BASE_URL}/api/auth/login`,
    JSON.stringify({ username: USERNAME, password: PASSWORD }),
    { headers: { 'Content-Type': 'application/json' } }
  );

  if (loginRes.status !== 200) {
    throw new Error(`로그인 실패 (상태 코드: ${loginRes.status}, 응답: ${loginRes.body})`);
  }

  const rawCookie = loginRes.headers['Set-Cookie'] || loginRes.headers['set-cookie'];
  if (!rawCookie) {
    throw new Error('로그인 응답에서 세션 쿠키를 찾지 못했습니다.');
  }
  const cookieHeader = String(rawCookie).split(';')[0];

  const beforeRes = http.get(`${BASE_URL}/api/wallet`, {
    headers: { Cookie: cookieHeader },
  });
  if (beforeRes.status !== 200) {
    throw new Error(`테스트 전 잔액 조회 실패 (상태 코드: ${beforeRes.status})`);
  }

  const beforeBalance = JSON.parse(beforeRes.body).balance;
  console.log(`[테스트 전 잔액] ${beforeBalance}원`);

  return { cookieHeader, beforeBalance };
}

export default function (data) {
  const res = http.post(
    `${BASE_URL}/api/wallet/charge`,
    JSON.stringify({ amount: 1000 }),
    {
      headers: {
        'Content-Type': 'application/json',
        Cookie: data.cookieHeader,
      },
    }
  );

  check(res, {
    '충전 성공(200)': (r) => r.status === 200,
  });
}

export function teardown(data) {
  const afterRes = http.get(`${BASE_URL}/api/wallet`, {
    headers: { Cookie: data.cookieHeader },
  });
  if (afterRes.status !== 200) {
    console.log(`[테스트 후 잔액 조회 실패] 상태 코드: ${afterRes.status}`);
    return;
  }

  const afterBalance = JSON.parse(afterRes.body).balance;
  const diff = afterBalance - data.beforeBalance;
  console.log(`[테스트 후 잔액] ${afterBalance}원 (증가액: +${diff}원 / 예상: +1000000원)`);
}

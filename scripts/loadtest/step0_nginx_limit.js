import http from 'k6/http';
import { check } from 'k6';
import { Counter } from 'k6/metrics';

const okCount = new Counter('status_200_ok');
const limitCount = new Counter('status_429_limited');
const otherCount = new Counter('status_other');

export const options = {
  hosts: {
    'office.cjsarkii.bond': '127.0.0.1',
  },
  scenarios: {
    nginx_rate_limit_check: {
      executor: 'constant-arrival-rate',
      rate: 30,
      timeUnit: '1s',
      duration: '5s',
      preAllocatedVUs: 20,
      maxVUs: 40,
    },
  },
};

export default function () {
  const res = http.get('https://office.cjsarkii.bond/api/products');

  if (res.status === 200) {
    okCount.add(1);
  } else if (res.status === 429) {
    limitCount.add(1);
  } else {
    otherCount.add(1);
  }

  check(res, {
    '정상(200) 또는 속도제한(429) 응답': (r) => r.status === 200 || r.status === 429,
  });
}

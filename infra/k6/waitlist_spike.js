import http from "k6/http";
import { check, sleep } from "k6";
import { randomString } from "https://jslib.k6.io/k6-utils/1.4.0/index.js";

const BASE_URL = __ENV.BASE_URL || "http://localhost:3000";

export const options = {
  stages: [
    { duration: "5s", target: 5 },
    { duration: "5s", target: 50 },
    { duration: "10s", target: 50 },
    { duration: "5s", target: 5 },
    { duration: "5s", target: 0 },
  ],
  thresholds: {
    http_req_duration: ["p(95)<1000"],
    http_req_failed: ["rate<0.05"],
    checks: ["rate>0.95"],
  },
};

export default function () {
  const email = `${randomString(12)}@spiketest.com`;
  const res = http.post(
    `${BASE_URL}/api/v1/waitlist`,
    JSON.stringify({ email }),
    { headers: { "Content-Type": "application/json" } },
  );

  check(res, {
    "status is 201": (r) => r.status === 201,
    "has data": (r) => !!JSON.parse(r.body).data,
    "no error": (r) => !JSON.parse(r.body).error,
  });

  sleep(0.3);
}

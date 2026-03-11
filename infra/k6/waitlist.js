import http from "k6/http";
import { check, sleep } from "k6";
import { randomString } from "https://jslib.k6.io/k6-utils/1.4.0/index.js";

const BASE_URL = __ENV.BASE_URL || "http://localhost:3000";

export const options = {
  scenarios: {
    happy_path: {
      executor: "constant-arrival-rate",
      rate: 15,
      timeUnit: "1m",
      duration: "30s",
      preAllocatedVUs: 2,
      exec: "happyPath",
    },
    duplicate_email: {
      executor: "shared-iterations",
      iterations: 3,
      vus: 1,
      startTime: "35s",
      exec: "duplicateEmail",
    },
    invalid_email: {
      executor: "shared-iterations",
      iterations: 2,
      vus: 1,
      startTime: "40s",
      exec: "invalidEmail",
    },
    empty_email: {
      executor: "shared-iterations",
      iterations: 2,
      vus: 1,
      startTime: "43s",
      exec: "emptyEmail",
    },
  },
  thresholds: {
    "http_req_duration{scenario:happy_path}": ["p(95)<500"],
    "checks{scenario:happy_path}": ["rate>0.99"],
    "checks{scenario:duplicate_email}": ["rate>0.99"],
    "checks{scenario:invalid_email}": ["rate>0.99"],
    "checks{scenario:empty_email}": ["rate>0.99"],
  },
};

export function happyPath() {
  const email = `${randomString(10)}@test.com`;
  const payload = JSON.stringify({ email });
  const params = { headers: { "Content-Type": "application/json" } };

  const res = http.post(`${BASE_URL}/api/v1/waitlist`, payload, params);

  check(res, {
    "status is 201": (r) => r.status === 201,
    "body has data": (r) => JSON.parse(r.body).data !== null,
    "no error": (r) => !JSON.parse(r.body).error,
  });
}

export function duplicateEmail() {
  const email = "duplicate-k6@test.com";
  const payload = JSON.stringify({ email });
  const params = { headers: { "Content-Type": "application/json" } };

  const res = http.post(`${BASE_URL}/api/v1/waitlist`, payload, params);

  check(res, {
    "duplicate returns 201": (r) => r.status === 201,
  });

  sleep(1);
}

export function invalidEmail() {
  const payload = JSON.stringify({ email: "not-an-email" });
  const params = { headers: { "Content-Type": "application/json" } };

  const res = http.post(`${BASE_URL}/api/v1/waitlist`, payload, params);

  check(res, {
    "invalid email returns 400": (r) => r.status === 400,
  });
}

export function emptyEmail() {
  const payload = JSON.stringify({ email: "" });
  const params = { headers: { "Content-Type": "application/json" } };

  const res = http.post(`${BASE_URL}/api/v1/waitlist`, payload, params);

  check(res, {
    "empty email returns 400": (r) => r.status === 400,
  });
}

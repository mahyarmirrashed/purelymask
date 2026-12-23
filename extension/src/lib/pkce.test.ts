import assert from "node:assert/strict";
import { test } from "node:test";

import { challengeOf, randomString } from "./pkce.ts";

test("challengeOf matches the example in RFC 7636 appendix B", async () => {
  const verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk";

  const challenge = await challengeOf(verifier);

  assert.equal(challenge, "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM");
});

test("randomString is a url-safe string of 43 characters, and differs each time", () => {
  const first = randomString();
  const second = randomString();

  assert.match(first, /^[A-Za-z0-9_-]{43}$/);
  assert.notEqual(first, second);
});

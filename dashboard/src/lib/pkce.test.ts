import { challengeOf, randomString } from "./pkce";
import { expect, test } from "vitest";

test("challengeOf matches the example in RFC 7636 appendix B", async () => {
  const verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk";

  const challenge = await challengeOf(verifier);

  expect(challenge).toBe("E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM");
});

test("randomString is a url-safe string of 43 characters, and differs each time", () => {
  const first = randomString();
  const second = randomString();

  expect(first).toMatch(/^[A-Za-z0-9_-]{43}$/);
  expect(second).not.toBe(first);
});

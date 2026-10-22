import { afterEach, describe, it, expect, vi } from "vitest";
import { api, APIError, setCSRF, query, date, trustLabels } from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
  setCSRF("");
});

describe("API recovery and session protection", () => {
  it.each([
    [new TypeError("Failed to fetch"), "Check your connection"],
    [new DOMException("expired", "TimeoutError"), "too long to respond"],
  ])(
    "explains connection failures without blaming credentials",
    async (failure, explanation) => {
      vi.stubGlobal("fetch", vi.fn().mockRejectedValue(failure));
      await expect(api("auth/security")).rejects.toThrow(explanation);
    },
  );
  it("keeps authentication status distinct from an outage", async () => {
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValue(
          new Response(JSON.stringify({ detail: "Please sign in again." }), {
            status: 401,
          }),
        ),
    );
    await expect(api("auth/security")).rejects.toMatchObject({
      status: 401,
      message: "Please sign in again.",
    });
  });
  it("hides internal server errors and rejects invalid success responses", async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ detail: "private database host" }), {
          status: 500,
        }),
      )
      .mockResolvedValueOnce(
        new Response("<html>proxy</html>", { status: 200 }),
      );
    vi.stubGlobal("fetch", fetch);
    await expect(api("auth/security")).rejects.toThrow(
      "temporarily unavailable",
    );
    await expect(api("auth/security")).rejects.toBeInstanceOf(APIError);
  });
  it("sends session cookies and the current CSRF token for account writes", async () => {
    const fetch = vi.fn().mockResolvedValue(new Response('{"message":"ok"}'));
    vi.stubGlobal("fetch", fetch);
    setCSRF("isolated-test-csrf");
    await api("auth/password/keep", "POST", {});
    expect(fetch).toHaveBeenCalledWith(
      "/api/v1/auth/password/keep",
      expect.objectContaining({
        credentials: "same-origin",
        headers: expect.objectContaining({
          "X-CSRF-Token": "isolated-test-csrf",
          "X-ReachAid-Request": "1",
        }),
      }),
    );
  });
});
describe("directory presentation", () => {
  it("encodes location and keyword filters without an accidental empty filter", () => {
    expect(
      query({ q: "care & support", city: "Otukpo", cost: "", open_now: false }),
    ).toBe("q=care+%26+support&city=Otukpo");
  });
  it("keeps unknown dates explicitly unknown", () => {
    expect(date(null)).toBe("Not confirmed");
  });
  it("distinguishes review from verification", () => {
    expect(trustLabels["under-review"]).toBe("Under review");
    expect(trustLabels["needs-reconfirmation"]).toBe("Needs reconfirmation");
  });
});

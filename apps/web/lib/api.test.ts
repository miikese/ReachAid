import { describe, it, expect } from "vitest";
import { query, date, trustLabels } from "./api";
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

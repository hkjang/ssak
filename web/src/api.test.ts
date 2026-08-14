import { describe, expect, it } from "vitest";
import { APIError, jsonBody } from "./api";

describe("API helpers", () => {
  it("keeps structured API error metadata", () => {
    const error = new APIError(412, {
      code: "DRAFT_CONFLICT",
      message: "conflict",
      traceId: "abc",
    });
    expect(error.status).toBe(412);
    expect(error.code).toBe("DRAFT_CONFLICT");
    expect(error.traceId).toBe("abc");
  });

  it("serializes request bodies", () => {
    expect(jsonBody({ ok: true })).toBe('{"ok":true}');
  });
});

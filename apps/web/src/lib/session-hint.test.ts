import { describe, expect, it } from "vitest";
import { isSessionKey } from "./session-hint";

describe("isSessionKey", () => {
	it.each([
		["sb-nzoabyslncicnstdhiqj-auth-token", true],
		["sb-abc-auth-token-code-verifier", false],
		["pouch-theme", false],
		["pouch-save-lists-dismissed", false],
		["", false],
	])("%j → %s", (key, want) => {
		expect(isSessionKey(key)).toBe(want);
	});
});

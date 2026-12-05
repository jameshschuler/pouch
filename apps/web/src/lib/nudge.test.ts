import { describe, expect, it } from "vitest";
import { shouldNudge } from "./nudge";

describe("shouldNudge", () => {
	const now = new Date("2026-12-04T09:00:00Z");

	it.each([
		["never dismissed", null, true],
		["dismissed yesterday", "2026-12-03T09:00:00Z", false],
		["dismissed 13 days ago", "2026-11-21T09:00:01Z", false],
		["dismissed exactly 14 days ago", "2026-11-20T09:00:00Z", true],
		["dismissed a month ago", "2026-11-04T09:00:00Z", true],
		["unreadable value", "soon", true],
	])("%s → %s", (_, dismissedAt, want) => {
		expect(shouldNudge(dismissedAt, now)).toBe(want);
	});
});

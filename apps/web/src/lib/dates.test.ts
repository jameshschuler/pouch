import { describe, expect, it } from "vitest";
import { formatWhen, recency } from "./dates";

const now = new Date(2026, 11, 1, 12, 0);

function timeAgo(ms: number): string {
	return new Date(now.getTime() - ms).toISOString();
}

describe("formatWhen", () => {
	it.each([
		["a few seconds ago", timeAgo(20_000), "just now"],
		["a time in the future", timeAgo(-60_000), "just now"],
		["one minute ago", timeAgo(60_000), "1 minute ago"],
		["minutes ago", timeAgo(59 * 60_000), "59 minutes ago"],
		["one hour ago", timeAgo(60 * 60_000), "1 hour ago"],
		["hours ago", timeAgo(23 * 60 * 60_000), "23 hours ago"],
		["one day ago", timeAgo(24 * 60 * 60_000), "yesterday"],
		["days ago", timeAgo(6 * 24 * 60 * 60_000), "6 days ago"],
		[
			"a week ago this year",
			new Date(2026, 10, 24, 12).toISOString(),
			"Nov 24",
		],
		["last year", new Date(2025, 11, 25, 12).toISOString(), "Dec 25, 2025"],
	])("shows %s", (_, iso, want) => {
		expect(formatWhen(iso, now)).toBe(want);
	});
});

describe("recency", () => {
	const now = new Date(2026, 11, 4, 9, 0);

	it.each([
		[new Date(2026, 11, 4, 0, 1), "Today"],
		[new Date(2026, 11, 4, 9, 30), "Today"],
		[new Date(2026, 11, 3, 23, 59), "Yesterday"],
		[new Date(2026, 11, 2, 12, 0), "Previous 7 days"],
		[new Date(2026, 10, 28, 12, 0), "Previous 7 days"],
		[new Date(2026, 10, 27, 12, 0), "Previous 30 days"],
		[new Date(2026, 10, 5, 12, 0), "Previous 30 days"],
		[new Date(2026, 10, 4, 12, 0), "Older"],
	])("puts %s under %s", (date, label) => {
		expect(recency(date.toISOString(), now)).toBe(label);
	});
});

import { describe, expect, it } from "vitest";
import { formatBookCount } from "./lists";

describe("formatBookCount", () => {
	it.each([
		[0, "0 books"],
		[1, "1 book"],
		[2, "2 books"],
		[120, "120 books"],
	])("formats %i as %s", (count, text) => {
		expect(formatBookCount(count)).toBe(text);
	});
});

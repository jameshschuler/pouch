import { describe, expect, it } from "vitest";
import { debounceWait } from "./timing";

describe("debounceWait", () => {
	it.each([
		["waits the full delay on the first change", 0, 250],
		["still waits the delay with time to spare", 200, 250],
		["shortens the wait as the max wait gets close", 400, 100],
		["updates right away once the max wait has passed", 700, 0],
	])("%s", (_name, msWaiting, want) => {
		expect(debounceWait(250, 500, msWaiting)).toBe(want);
	});

	it("is a plain debounce without a max wait", () => {
		expect(debounceWait(250, Number.POSITIVE_INFINITY, 10_000)).toBe(250);
	});
});

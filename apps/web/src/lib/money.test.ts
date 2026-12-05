import { describe, expect, it } from "vitest";
import { formatPrice, parsePrice, priceInput } from "./money";

describe("formatPrice", () => {
	it.each([
		[1800, "USD", "$18.00"],
		[124950, "CAD", "CA$1,249.50"],
		[0, "USD", "$0.00"],
		[350000, "JPY", "¥3,500"],
		[2399, "EUR", "€23.99"],
	])("formats %i %s as %s", (cents, currency, text) => {
		expect(formatPrice(cents, currency)).toBe(text);
	});
});

describe("parsePrice", () => {
	it.each([
		["45", 4500],
		["45.5", 4550],
		["45.50", 4550],
		[" $45.00 ", 4500],
		["1,249.50", 124950],
		["0", 0],
		["", null],
		["   ", null],
		["abc", undefined],
		["-5", undefined],
		["45.555", undefined],
		["1e3", undefined],
		["45.", undefined],
	])("reads %j as %j", (text, cents) => {
		expect(parsePrice(text)).toBe(cents);
	});
});

describe("priceInput", () => {
	it.each([
		[4500, "45.00"],
		[124950, "1249.50"],
		[null, ""],
	])("shows %j as %j", (cents, text) => {
		expect(priceInput(cents)).toBe(text);
	});
});

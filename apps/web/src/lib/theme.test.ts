import { afterEach, describe, expect, it, vi } from "vitest";
import {
	applyTheme,
	isDark,
	readTheme,
	saveTheme,
	storedTheme,
	themeColors,
	themeScript,
	themeStorageKey,
} from "./theme";

function fakeBrowser(stored: string | null, systemDark: boolean) {
	const page = { dark: false, colorScheme: "", themeColor: "" };
	const storage = new Map<string, string>();
	if (stored !== null) {
		storage.set(themeStorageKey, stored);
	}
	vi.stubGlobal("localStorage", {
		getItem: (key: string) => storage.get(key) ?? null,
		setItem: (key: string, value: string) => storage.set(key, value),
	});
	vi.stubGlobal("matchMedia", () => ({ matches: systemDark }));
	vi.stubGlobal("document", {
		documentElement: {
			classList: {
				toggle: (_name: string, on: boolean) => {
					page.dark = on;
				},
			},
			style: {
				set colorScheme(value: string) {
					page.colorScheme = value;
				},
			},
		},
		querySelector: () => ({
			setAttribute: (_name: string, value: string) => {
				page.themeColor = value;
			},
		}),
	});
	return { page, storage };
}

function brokenStorage() {
	vi.stubGlobal("localStorage", {
		getItem: () => {
			throw new Error("storage is disabled");
		},
		setItem: () => {
			throw new Error("storage is disabled");
		},
	});
}

afterEach(() => {
	vi.unstubAllGlobals();
});

describe("readTheme", () => {
	it.each([
		["light", "light"],
		["dark", "dark"],
		["system", "system"],
		[null, "system"],
		["purple", "system"],
	] as const)("reads %s as %s", (value, theme) => {
		expect(readTheme(value)).toBe(theme);
	});
});

describe("isDark", () => {
	it.each([
		["light", true, false],
		["light", false, false],
		["dark", false, true],
		["dark", true, true],
		["system", true, true],
		["system", false, false],
	] as const)("%s with a dark system (%s) is dark: %s", (theme, systemDark, dark) => {
		expect(isDark(theme, systemDark)).toBe(dark);
	});
});

describe("themeScript", () => {
	it.each([
		["light", true],
		["dark", false],
		["system", true],
		["system", false],
		[null, true],
	] as const)("paints the same as applyTheme for %s with a dark system (%s)", (stored, systemDark) => {
		const { page: beforeReact } = fakeBrowser(stored, systemDark);
		new Function(themeScript)();

		const { page: afterReact } = fakeBrowser(stored, systemDark);
		applyTheme(storedTheme());

		expect(beforeReact).toEqual(afterReact);
	});
});

describe("applyTheme", () => {
	it("makes the page and the browser bar dark", () => {
		const { page } = fakeBrowser(null, false);

		applyTheme("dark");

		expect(page).toEqual({
			dark: true,
			colorScheme: "dark",
			themeColor: themeColors.dark,
		});
	});
});

describe("storedTheme and saveTheme", () => {
	it("saves a theme and reads it back", () => {
		const { storage } = fakeBrowser(null, false);

		saveTheme("dark");

		expect(storage.get(themeStorageKey)).toBe("dark");
		expect(storedTheme()).toBe("dark");
	});

	it("falls back to system when storage is disabled", () => {
		brokenStorage();

		expect(storedTheme()).toBe("system");
		expect(() => saveTheme("dark")).not.toThrow();
	});
});

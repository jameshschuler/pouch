export type Theme = "light" | "dark" | "system";

export const themeStorageKey = "pouch-theme";

export const themeColors = { light: "#fdfdfd", dark: "#070503" };

const darkQuery = "(prefers-color-scheme: dark)";

export function readTheme(value: string | null): Theme {
	return value === "light" || value === "dark" ? value : "system";
}

export function isDark(theme: Theme, systemDark: boolean): boolean {
	return theme === "dark" || (theme === "system" && systemDark);
}

export function storedTheme(): Theme {
	try {
		return readTheme(localStorage.getItem(themeStorageKey));
	} catch {
		return "system";
	}
}

export function saveTheme(theme: Theme) {
	try {
		localStorage.setItem(themeStorageKey, theme);
	} catch {}
}

export function applyTheme(theme: Theme) {
	const dark = isDark(theme, matchMedia(darkQuery).matches);
	document.documentElement.classList.toggle("dark", dark);
	document.documentElement.style.colorScheme = dark ? "dark" : "light";
	document
		.querySelector('meta[name="theme-color"]')
		?.setAttribute("content", dark ? themeColors.dark : themeColors.light);
}

export function watchSystemTheme(onChange: () => void): () => void {
	const media = matchMedia(darkQuery);
	media.addEventListener("change", onChange);
	return () => media.removeEventListener("change", onChange);
}

// Runs in <head> before the page paints, so a saved dark theme never flashes light first.
export const themeScript = `(function () {
	var theme = null;
	try { theme = localStorage.getItem(${JSON.stringify(themeStorageKey)}); } catch (e) {}
	var dark = theme === "dark" || (theme !== "light" && matchMedia(${JSON.stringify(darkQuery)}).matches);
	document.documentElement.classList.toggle("dark", dark);
	document.documentElement.style.colorScheme = dark ? "dark" : "light";
	var meta = document.querySelector('meta[name="theme-color"]');
	if (meta) { meta.setAttribute("content", dark ? ${JSON.stringify(themeColors.dark)} : ${JSON.stringify(themeColors.light)}); }
})();`;

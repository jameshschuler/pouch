import { useEffect, useState } from "react";
import {
	applyTheme,
	saveTheme,
	storedTheme,
	type Theme,
	themeStorageKey,
	watchSystemTheme,
} from "#/lib/theme";

export function useTheme() {
	const [theme, setTheme] = useState<Theme>();

	useEffect(() => {
		setTheme(storedTheme());
		const onStorage = (event: StorageEvent) => {
			if (event.key === themeStorageKey) {
				setTheme(storedTheme());
			}
		};
		window.addEventListener("storage", onStorage);
		return () => window.removeEventListener("storage", onStorage);
	}, []);

	useEffect(() => {
		if (!theme) {
			return;
		}
		applyTheme(theme);
		if (theme === "system") {
			return watchSystemTheme(() => applyTheme("system"));
		}
	}, [theme]);

	function chooseTheme(next: Theme) {
		saveTheme(next);
		setTheme(next);
	}

	return { theme, chooseTheme };
}

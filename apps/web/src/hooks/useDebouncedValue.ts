import { useEffect, useRef, useState } from "react";
import { debounceWait } from "#/lib/timing";

export function useDebouncedValue<T>(
	value: T,
	delayMs: number,
	maxWaitMs = Number.POSITIVE_INFINITY,
): T {
	const [debounced, setDebounced] = useState(value);
	const waitingSince = useRef<number | null>(null);

	useEffect(() => {
		waitingSince.current ??= Date.now();
		const wait = debounceWait(
			delayMs,
			maxWaitMs,
			Date.now() - waitingSince.current,
		);
		const timeout = setTimeout(() => {
			waitingSince.current = null;
			setDebounced(value);
		}, wait);
		return () => clearTimeout(timeout);
	}, [value, delayMs, maxWaitMs]);

	return debounced;
}

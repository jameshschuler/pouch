export function debounceWait(
	delayMs: number,
	maxWaitMs: number,
	msWaiting: number,
): number {
	return Math.max(0, Math.min(delayMs, maxWaitMs - msWaiting));
}

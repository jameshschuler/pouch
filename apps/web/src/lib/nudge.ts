export const saveListsNudgeKey = "pouch-save-lists-dismissed";

const snoozeMs = 14 * 24 * 60 * 60 * 1000;

export function shouldNudge(dismissedAt: string | null, now: Date): boolean {
	const dismissed = dismissedAt === null ? Number.NaN : Date.parse(dismissedAt);
	return Number.isNaN(dismissed) || now.getTime() - dismissed >= snoozeMs;
}

export function storedDismissal(): string | null {
	try {
		return localStorage.getItem(saveListsNudgeKey);
	} catch {
		return null;
	}
}

export function saveDismissal(now: Date) {
	try {
		localStorage.setItem(saveListsNudgeKey, now.toISOString());
	} catch {}
}

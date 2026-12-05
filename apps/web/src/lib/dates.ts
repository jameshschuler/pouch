const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

const relative = new Intl.RelativeTimeFormat("en-US", { numeric: "auto" });

export type Recency =
	| "Today"
	| "Yesterday"
	| "Previous 7 days"
	| "Previous 30 days"
	| "Older";

export function recency(iso: string, now: Date): Recency {
	const startOfDay = (date: Date) =>
		new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
	const days = Math.round((startOfDay(now) - startOfDay(new Date(iso))) / day);
	if (days <= 0) {
		return "Today";
	}
	if (days === 1) {
		return "Yesterday";
	}
	if (days < 7) {
		return "Previous 7 days";
	}
	if (days < 30) {
		return "Previous 30 days";
	}
	return "Older";
}

export function formatWhen(iso: string, now: Date): string {
	const date = new Date(iso);
	const ago = now.getTime() - date.getTime();
	if (ago < minute) {
		return "just now";
	}
	if (ago < hour) {
		return relative.format(-Math.floor(ago / minute), "minute");
	}
	if (ago < day) {
		return relative.format(-Math.floor(ago / hour), "hour");
	}
	if (ago < 7 * day) {
		return relative.format(-Math.floor(ago / day), "day");
	}
	return date.toLocaleDateString("en-US", {
		month: "short",
		day: "numeric",
		year: date.getFullYear() === now.getFullYear() ? undefined : "numeric",
	});
}

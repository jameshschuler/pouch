import type { ListType } from "#/types/api";

export function formatItemCount(count: number): string {
	return count === 1 ? "1 item" : `${count} items`;
}

export const listTypeValues = [
	"books",
	"anything",
] as const satisfies readonly ListType[];

export function isListType(value: unknown): value is ListType {
	return listTypeValues.some((type) => type === value);
}

export function linkHost(url: string): string {
	return new URL(url).hostname.replace(/^www\./, "");
}

export function isWebLink(value: string): boolean {
	try {
		const { protocol, hostname } = new URL(value);
		return (protocol === "http:" || protocol === "https:") && hostname !== "";
	} catch {
		return false;
	}
}

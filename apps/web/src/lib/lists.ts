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

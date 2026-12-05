import type { Item, Member } from "#/types/api";

export const maxNameLength = 50;

export function tidyName(text: string): string {
	return text.trim().replace(/\s+/g, " ");
}

export function needsName(members: Member[]): boolean {
	return (
		members.length > 1 &&
		members.some((member) => member.you && member.name === null)
	);
}

export function addedByName(
	item: Item,
	names: Record<string, string>,
): string | null {
	if (item.addedByYou || item.addedBy === null) {
		return null;
	}
	return names[item.addedBy] ?? null;
}

import type { Item, Member, MemberRole } from "#/types/api";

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

export function canRemoveMember(viewer: MemberRole, member: Member): boolean {
	return viewer === "owner" && member.role === "editor" && !member.you;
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

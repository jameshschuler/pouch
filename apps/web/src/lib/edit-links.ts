import type { OpenedEditLink } from "#/types/api";
import { api } from "./api";

export function editLinkUrl(origin: string, token: string): string {
	return `${origin}/edit/${token}`;
}

export function withoutProtocol(url: string): string {
	return url.replace(/^https?:\/\//, "");
}

const savedKey = (listId: string) => `pouch:edit-link-saved:${listId}`;

export function isEditLinkSaved(storage: Storage, listId: string): boolean {
	return storage.getItem(savedKey(listId)) === "true";
}

export function markEditLinkSaved(storage: Storage, listId: string): void {
	storage.setItem(savedKey(listId), "true");
}

export function openEditLink(token: string): Promise<OpenedEditLink> {
	return api<OpenedEditLink>("/edit-links/open", {
		method: "POST",
		body: JSON.stringify({ token }),
	});
}

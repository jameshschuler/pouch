import type { OpenedEditLink } from "#/types/api";
import { api } from "./api";

export function editLinkUrl(origin: string, token: string): string {
	return `${origin}/edit/${token}`;
}

export function withoutProtocol(url: string): string {
	return url.replace(/^https?:\/\//, "");
}

export function openEditLink(token: string): Promise<OpenedEditLink> {
	return api<OpenedEditLink>("/edit-links/open", {
		method: "POST",
		body: JSON.stringify({ token }),
	});
}

import type { QueryClient } from "@tanstack/react-query";
import { notFound, redirect } from "@tanstack/react-router";
import type { OpenedEditLink } from "#/types/api";
import { api } from "./api";
import { ApiError } from "./http-errors";
import { listsQuery } from "./queries";

export type ListLinkKind = "edit" | "collaborator";

const linkPaths: Record<ListLinkKind, string> = {
	edit: "edit",
	collaborator: "join",
};

const openPaths: Record<ListLinkKind, string> = {
	edit: "/edit-links/open",
	collaborator: "/collaborator-links/open",
};

export function listLinkUrl(
	kind: ListLinkKind,
	origin: string,
	token: string,
): string {
	return `${origin}/${linkPaths[kind]}/${token}`;
}

export function withoutProtocol(url: string): string {
	return url.replace(/^https?:\/\//, "");
}

export function openListLink(
	kind: ListLinkKind,
	token: string,
): Promise<OpenedEditLink> {
	return api<OpenedEditLink>(openPaths[kind], {
		method: "POST",
		body: JSON.stringify({ token }),
	});
}

export async function openListLinkAndRedirect(
	kind: ListLinkKind,
	token: string,
	queryClient: QueryClient,
): Promise<never> {
	const opened = await openListLink(kind, token).catch((error: unknown) => {
		if (error instanceof ApiError && error.status === 404) {
			throw notFound();
		}
		throw error;
	});
	queryClient.invalidateQueries({ queryKey: listsQuery.queryKey });
	throw redirect({
		to: "/lists/$slug",
		params: { slug: opened.shareSlug },
		replace: true,
	});
}

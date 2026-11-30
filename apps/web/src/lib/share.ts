import type { SharedList } from "#/types/api";
import { formatItemCount } from "./lists";

export function shareLinkUrl(origin: string, slug: string): string {
	return `${origin}/l/${slug}`;
}

export function shareMeta(list: SharedList) {
	const description = `${formatItemCount(list.items.length)} on Pouch`;
	const image = list.items.find((item) => item.imageUrl)?.imageUrl;
	return [
		{ title: `${list.title} · Pouch` },
		{ name: "description", content: description },
		{ property: "og:title", content: list.title },
		{ property: "og:description", content: description },
		{ property: "og:type", content: "website" },
		...(image ? [{ property: "og:image", content: image }] : []),
		{
			name: "twitter:card",
			content: image ? "summary_large_image" : "summary",
		},
	];
}

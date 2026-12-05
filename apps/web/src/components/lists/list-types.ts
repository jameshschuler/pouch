import { BookOpenIcon, GiftIcon, type LucideIcon } from "lucide-react";
import type { ListType } from "#/types/api";

interface ListTypeCopy {
	label: string;
	description: string;
	icon: LucideIcon;
}

export const listTypes: Record<ListType, ListTypeCopy> = {
	books: {
		label: "Books",
		description: "Add books from Open Library.",
		icon: BookOpenIcon,
	},
	anything: {
		label: "Anything",
		description: "Add anything, with an optional link.",
		icon: GiftIcon,
	},
};

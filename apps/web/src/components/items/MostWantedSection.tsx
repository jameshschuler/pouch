import { StarIcon } from "lucide-react";
import type { Item, ListType, Viewer } from "#/types/api";
import { ItemCards } from "./ItemCards";

interface MostWantedSectionProps {
	items: Item[];
	slug: string;
	viewer: Viewer;
	listType: ListType;
}

export function MostWantedSection({
	items,
	slug,
	viewer,
	listType,
}: MostWantedSectionProps) {
	return (
		<section className="flex flex-col gap-3">
			<h2 className="flex items-center gap-2 text-base font-semibold">
				<StarIcon className="size-4 fill-primary text-primary" aria-hidden />
				Most wanted
			</h2>
			<ItemCards
				label="Most wanted"
				items={items}
				slug={slug}
				viewer={viewer}
				listType={listType}
			/>
		</section>
	);
}

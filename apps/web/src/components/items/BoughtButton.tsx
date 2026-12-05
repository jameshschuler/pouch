import { Button } from "#/components/ui/button";
import { useSetBought } from "#/hooks/useSetBought";
import type { Item } from "#/types/api";

interface BoughtButtonProps {
	item: Item;
	slug: string;
}

export function BoughtButton({ item, slug }: BoughtButtonProps) {
	const setBought = useSetBought(slug);
	const bought = item.boughtAt !== null;

	return (
		<div className="flex shrink-0 flex-col items-end gap-1 self-center">
			<Button
				variant={bought ? "ghost" : "outline"}
				size="sm"
				disabled={setBought.isPending}
				onClick={() => setBought.mutate({ itemId: item.id, bought: !bought })}
			>
				{bought ? "Undo purchased" : "Mark as purchased"}
				<span className="sr-only"> {item.title}</span>
			</Button>
			{setBought.error && (
				<p role="alert" className="text-xs text-destructive">
					Couldn't save
				</p>
			)}
		</div>
	);
}

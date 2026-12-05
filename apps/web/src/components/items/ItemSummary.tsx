import { Badge } from "#/components/ui/badge";
import { formatPrice } from "#/lib/money";
import type { Item } from "#/types/api";

export function ItemSummary({ item }: { item: Item }) {
	return (
		<>
			{item.url ? (
				<a
					href={item.url}
					target="_blank"
					rel="noopener noreferrer"
					className="line-clamp-2 self-start rounded-xs text-base font-semibold underline-offset-4 outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
				>
					{item.title}
				</a>
			) : (
				<p className="line-clamp-2 text-base font-semibold">{item.title}</p>
			)}
			{(item.store || item.priceCents !== null) && (
				<div className="mt-1 flex min-w-0 flex-wrap items-center gap-2">
					{item.store && (
						<Badge variant="secondary" className="max-w-full">
							<span className="truncate">{item.store}</span>
						</Badge>
					)}
					{item.priceCents !== null && item.currency && (
						<span className="text-base whitespace-nowrap tabular-nums">
							{formatPrice(item.priceCents, item.currency)}
						</span>
					)}
				</div>
			)}
		</>
	);
}

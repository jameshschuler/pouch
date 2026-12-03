import { Link } from "@tanstack/react-router";
import { formatItemCount, formatListTimes } from "#/lib/lists";
import type { ListSummary } from "#/types/api";
import { listTypes } from "./list-types";

export function ListCard({ list }: { list: ListSummary }) {
	return (
		<li className="min-w-0">
			<Link
				to="/lists/$slug"
				params={{ slug: list.shareSlug }}
				className="flex min-w-0 flex-col gap-1 rounded-lg border border-border bg-card p-4 outline-none hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50"
			>
				<span className="truncate text-base font-semibold">{list.title}</span>
				<span className="text-xs text-muted-foreground tabular-nums">
					{listTypes[list.type].label} · {formatItemCount(list.itemCount)}
				</span>
				<span className="text-xs text-muted-foreground">
					{formatListTimes(list.createdAt, list.updatedAt, new Date())}
				</span>
			</Link>
		</li>
	);
}

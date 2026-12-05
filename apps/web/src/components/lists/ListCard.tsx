import { Link } from "@tanstack/react-router";
import { formatWhen } from "#/lib/dates";
import { formatItemCount } from "#/lib/lists";
import type { ListSummary } from "#/types/api";
import { ListPreview } from "./ListPreview";
import { listTypes } from "./list-types";

export function ListCard({ list }: { list: ListSummary }) {
	const { icon: Icon, label } = listTypes[list.type];

	return (
		<li className="min-w-0">
			<Link
				to="/lists/$slug"
				params={{ slug: list.shareSlug }}
				className="flex min-w-0 flex-col gap-3 rounded-lg border border-border bg-card p-3 outline-none hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50"
			>
				<span className="flex min-w-0 items-center gap-2 px-1">
					<Icon
						className="size-4 shrink-0 text-muted-foreground"
						aria-label={label}
					/>
					<span className="truncate text-base font-semibold">{list.title}</span>
				</span>
				<ListPreview list={list} />
				<span className="px-1 text-xs text-muted-foreground tabular-nums">
					{formatItemCount(list.itemCount)} · Updated{" "}
					{formatWhen(list.updatedAt, new Date())}
				</span>
			</Link>
		</li>
	);
}

import { cn } from "cn";
import type { ListSummary } from "#/types/api";
import { listTypes } from "./list-types";

export function ListPreview({ list }: { list: ListSummary }) {
	const { icon: Icon } = listTypes[list.type];
	if (list.preview.length === 0) {
		return (
			<div className="flex h-28 items-center justify-center rounded-md bg-muted/50 text-xs text-muted-foreground">
				No items yet
			</div>
		);
	}
	return (
		<div className="grid h-28 grid-cols-4 gap-2 rounded-md bg-muted/50 p-2">
			{list.preview.map((item) =>
				item.imageUrl ? (
					<img
						key={item.id}
						src={item.imageUrl}
						alt=""
						loading="lazy"
						className={cn(
							"h-full w-full min-w-0 bg-card object-cover",
							list.type === "books" ? "rounded-xs" : "rounded-sm",
						)}
					/>
				) : (
					<span
						key={item.id}
						title={item.title}
						className="flex h-full min-w-0 items-center justify-center rounded-sm bg-card text-muted-foreground"
					>
						<Icon className="size-5" aria-hidden />
						<span className="sr-only">{item.title}</span>
					</span>
				),
			)}
		</div>
	);
}

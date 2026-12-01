import { Skeleton } from "#/components/ui/skeleton";
import { BookCover } from "./BookCover";

const rows = ["first", "second", "third", "fourth"];

export function BookResultsSkeleton() {
	return (
		<output aria-label="Searching Open Library" className="flex flex-col gap-2">
			{rows.map((row) => (
				<div
					key={row}
					className="flex gap-3 rounded-lg border border-border bg-card p-4"
				>
					<BookCover />
					<div className="flex flex-col gap-2">
						<Skeleton className="h-4 w-40" />
						<Skeleton className="h-3 w-28" />
					</div>
				</div>
			))}
		</output>
	);
}

import { Skeleton } from "#/components/ui/skeleton";

const cards = ["first", "second", "third"];

export function ListCardsSkeleton() {
	return (
		<output
			aria-label="Loading your lists"
			className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3"
		>
			{cards.map((card) => (
				<div
					key={card}
					className="flex flex-col gap-3 rounded-lg border border-border bg-card p-3"
				>
					<Skeleton className="mx-1 h-4 w-40" />
					<Skeleton className="h-28 rounded-md" />
					<Skeleton className="mx-1 h-3 w-32" />
				</div>
			))}
		</output>
	);
}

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
					className="flex flex-col gap-2 rounded-lg border border-border bg-card p-4"
				>
					<Skeleton className="h-4 w-40" />
					<Skeleton className="h-3 w-16" />
				</div>
			))}
		</output>
	);
}

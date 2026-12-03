import { formatAuthors } from "#/lib/books";

interface BookDetailsProps {
	title: string;
	authors: string[];
	year?: number | null;
	isbn?: string | null;
}

export function BookDetails({ title, authors, year, isbn }: BookDetailsProps) {
	const byline = formatAuthors(authors);
	return (
		<>
			<p className="line-clamp-2 text-base font-semibold">{title}</p>
			{byline && (
				<p className="truncate text-base text-muted-foreground">{byline}</p>
			)}
			{year != null && (
				<p className="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
					{year}
				</p>
			)}
			{isbn && (
				<p className="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
					ISBN {isbn}
				</p>
			)}
		</>
	);
}

import type { Item, ListType } from "#/types/api";
import { parseCsv, toCsv, unescapeFormula } from "./csv";

const columns = [
	"Title",
	"Authors",
	"Year",
	"ISBN",
	"Link",
	"Note",
	"Purchased",
	"Open Library work",
	"Cover",
];

export interface ImportRow {
	title: string;
	authors: string[];
	year?: number;
	isbn: string;
	link: string;
	note: string;
	workId: string;
	coverId?: number;
}

export interface ImportItem {
	title: string;
	workId?: string;
	authors?: string[];
	publishedYear?: number;
	isbn?: string;
	coverId?: number;
	url?: string;
	notes?: string;
}

export function itemsToCsv(items: Item[]): string {
	return toCsv([
		columns,
		...items.map((item) => [
			item.title,
			item.authors.join("; "),
			item.publishedYear?.toString() ?? "",
			item.isbn ?? "",
			item.url ?? "",
			item.notes ?? "",
			item.boughtAt ? "Yes" : "",
			item.workId ?? "",
			item.imageUrl ?? "",
		]),
	]);
}

export function csvFileName(title: string): string {
	const name = title
		.toLowerCase()
		.replace(/[^\p{L}\p{N}]+/gu, "-")
		.replace(/^-|-$/g, "");
	return `${name || "list"}.csv`;
}

export function readImportCsv(text: string): ImportRow[] {
	const [header, ...rows] = parseCsv(text);
	if (!header) {
		throw new Error("This file is empty.");
	}
	const index = new Map(
		header.map((name, i) => [name.trim().toLowerCase(), i]),
	);
	if (!index.has("title")) {
		throw new Error("The file needs a Title column.");
	}
	const cell = (row: string[], column: string) =>
		unescapeFormula((row[index.get(column.toLowerCase()) ?? -1] ?? "").trim());

	return rows
		.map((row) => ({
			title: cell(row, "Title"),
			authors: cell(row, "Authors")
				.split(";")
				.map((author) => author.trim())
				.filter(Boolean),
			year: /^\d{1,4}$/.test(cell(row, "Year"))
				? Number(cell(row, "Year"))
				: undefined,
			isbn: cell(row, "ISBN"),
			link: cell(row, "Link"),
			note: cell(row, "Note"),
			workId: cell(row, "Open Library work"),
			coverId: coverIdFromUrl(cell(row, "Cover")),
		}))
		.filter((row) => row.title !== "");
}

function coverIdFromUrl(url: string): number | undefined {
	const match = url.match(/\/b\/id\/(\d+)-/);
	return match ? Number(match[1]) : undefined;
}

export function guessListType(rows: ImportRow[]): ListType {
	const looksLikeBooks = rows.some(
		(row) => row.workId || row.isbn || row.authors.length > 0,
	);
	return looksLikeBooks ? "books" : "anything";
}

export function importItems(rows: ImportRow[], type: ListType): ImportItem[] {
	return rows.map((row) =>
		type === "books"
			? {
					title: row.title,
					workId: row.workId || undefined,
					authors: row.authors,
					publishedYear: row.year,
					isbn: row.isbn || undefined,
					coverId: row.workId ? row.coverId : undefined,
					notes: row.note || undefined,
				}
			: {
					title: row.title,
					url: row.link || undefined,
					notes: row.note || undefined,
				},
	);
}

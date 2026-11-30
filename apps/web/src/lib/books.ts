const namedAuthors = 2;

export function formatAuthors(names: string[]): string {
	const authors = [...new Set(names)];
	if (authors.length <= namedAuthors) {
		return authors.join(" and ");
	}
	const others = authors.length - namedAuthors;
	return `${authors.slice(0, namedAuthors).join(", ")} and ${others} more`;
}

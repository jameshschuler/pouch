import { NotFound } from "#/components/shared/NotFound";

export function SharedListNotFound() {
	return (
		<NotFound
			title="List not found"
			description="This link doesn't open any list."
		/>
	);
}

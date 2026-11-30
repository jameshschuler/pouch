import { NotFound } from "#/components/shared/NotFound";

export function EditLinkNotFound() {
	return (
		<NotFound
			title="Edit link not found"
			description="This link doesn't open any list."
		/>
	);
}

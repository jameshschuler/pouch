import { NotFound } from "#/components/shared/NotFound";

export function CollaboratorLinkNotFound() {
	return (
		<NotFound
			title="Collaborator link not found"
			description="This link doesn't open any list."
		/>
	);
}

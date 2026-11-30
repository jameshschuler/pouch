import { Notice } from "#/components/shared/Notice";
import { Button } from "#/components/ui/button";
import { NewListDialog } from "./NewListDialog";

export function ListsEmptyState() {
	return (
		<Notice
			title="No lists yet"
			description="Make a list of things you'd like. Share the link, and people can mark the ones they've bought."
		>
			<NewListDialog trigger={<Button>Create your first list</Button>} />
		</Notice>
	);
}

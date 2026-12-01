import { Notice } from "#/components/shared/Notice";
import { Button } from "#/components/ui/button";
import { ImportListDialog } from "./ImportListDialog";
import { NewListDialog } from "./NewListDialog";

export function ListsEmptyState() {
	return (
		<Notice
			title="No lists yet"
			description="Make a list of things you'd like, then share it."
		>
			<div className="flex flex-wrap gap-2">
				<NewListDialog trigger={<Button>Create your first list</Button>} />
				<ImportListDialog
					trigger={<Button variant="outline">Import a list</Button>}
				/>
			</div>
		</Notice>
	);
}

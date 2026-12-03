import { WelcomeBanner } from "#/components/shared/WelcomeBanner";
import { Button } from "#/components/ui/button";
import { ImportListDialog } from "./ImportListDialog";
import { NewListDialog } from "./NewListDialog";

export function ListsEmptyState() {
	return (
		<WelcomeBanner>
			<div className="flex flex-wrap gap-2">
				<NewListDialog trigger={<Button>Create your first list</Button>} />
				<ImportListDialog
					trigger={<Button variant="outline">Import a list</Button>}
				/>
			</div>
		</WelcomeBanner>
	);
}

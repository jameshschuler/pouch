import { ImportListDialog } from "#/components/lists/ImportListDialog";
import { NewListDialog } from "#/components/lists/NewListDialog";
import { Button } from "#/components/ui/button";

export function LandingActions() {
	return (
		<div className="flex flex-wrap gap-2">
			<NewListDialog trigger={<Button size="lg">Start a list</Button>} />
			<ImportListDialog
				trigger={
					<Button size="lg" variant="ghost">
						Import a list
					</Button>
				}
			/>
		</div>
	);
}

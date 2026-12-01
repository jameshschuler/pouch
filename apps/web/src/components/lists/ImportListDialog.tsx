import { useState } from "react";
import { SheetDialogContent } from "#/components/shared/SheetDialogContent";
import {
	Dialog,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "#/components/ui/dialog";
import { ImportListForm } from "./ImportListForm";

export function ImportListDialog({ trigger }: { trigger: React.ReactElement }) {
	const [open, setOpen] = useState(false);

	return (
		<Dialog open={open} onOpenChange={setOpen}>
			<DialogTrigger render={trigger} />
			<SheetDialogContent>
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">Import a list</DialogTitle>
				</DialogHeader>
				<ImportListForm />
			</SheetDialogContent>
		</Dialog>
	);
}

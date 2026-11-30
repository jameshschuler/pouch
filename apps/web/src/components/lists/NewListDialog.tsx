import { SheetDialogContent } from "#/components/shared/SheetDialogContent";
import {
	Dialog,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "#/components/ui/dialog";
import { NewListForm } from "./NewListForm";

export function NewListDialog({ trigger }: { trigger: React.ReactElement }) {
	return (
		<Dialog>
			<DialogTrigger render={trigger} />
			<SheetDialogContent>
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">New list</DialogTitle>
				</DialogHeader>
				<NewListForm />
			</SheetDialogContent>
		</Dialog>
	);
}

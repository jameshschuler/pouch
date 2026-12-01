import { LinkField } from "#/components/shared/LinkField";
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { listLinkUrl } from "#/lib/edit-links";

interface EditLinkDialogProps {
	editToken: string;
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

export function EditLinkDialog({
	editToken,
	open,
	onOpenChange,
}: EditLinkDialogProps) {
	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent className="sm:max-w-md">
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">
						Open on another device
					</DialogTitle>
				</DialogHeader>
				<LinkField
					label="Edit link"
					url={listLinkUrl("edit", window.location.origin, editToken)}
				/>
			</DialogContent>
		</Dialog>
	);
}

import { LinkField } from "#/components/shared/LinkField";
import {
	Dialog,
	DialogContent,
	DialogDescription,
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
					<DialogTitle className="leading-normal">Your edit link</DialogTitle>
					<DialogDescription>
						Use this link to edit the list on another device.
					</DialogDescription>
				</DialogHeader>
				<LinkField
					label="Your edit link"
					url={listLinkUrl("edit", window.location.origin, editToken)}
				/>
			</DialogContent>
		</Dialog>
	);
}

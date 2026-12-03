import { Link } from "@tanstack/react-router";
import { LinkField } from "#/components/shared/LinkField";
import { buttonVariants } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { useAuthUser } from "#/hooks/useAuthUser";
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
	const user = useAuthUser();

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
				{user?.is_anonymous && (
					<div className="flex flex-wrap items-center justify-between gap-2">
						<p className="text-base text-muted-foreground">
							Or log in to get your lists on any device.
						</p>
						<Link
							to="/login"
							className={buttonVariants({ variant: "outline", size: "sm" })}
						>
							Log in
						</Link>
					</div>
				)}
			</DialogContent>
		</Dialog>
	);
}

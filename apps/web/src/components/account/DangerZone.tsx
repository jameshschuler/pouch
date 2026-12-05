import { useState } from "react";
import { Button } from "#/components/ui/button";
import { DeleteAccountDialog } from "./DeleteAccountDialog";

export function DangerZone() {
	const [deleting, setDeleting] = useState(false);

	return (
		<section className="flex flex-col gap-3">
			<h2 className="text-base font-medium text-destructive">Danger zone</h2>
			<div className="flex flex-col gap-3 rounded-lg border border-destructive/40 p-4 sm:flex-row sm:items-center sm:justify-between">
				<div className="flex min-w-0 flex-col gap-1">
					<p className="font-medium">Delete account</p>
					<p className="text-muted-foreground">
						Deletes your account and the lists only you own.
					</p>
				</div>
				<Button
					variant="destructive"
					className="shrink-0 self-start sm:self-center"
					onClick={() => setDeleting(true)}
				>
					Delete account
				</Button>
			</div>
			<DeleteAccountDialog open={deleting} onOpenChange={setDeleting} />
		</section>
	);
}

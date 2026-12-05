import { ConfirmDialog } from "#/components/shared/ConfirmDialog";
import { useDeleteAccount } from "#/hooks/useDeleteAccount";

interface DeleteAccountDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

export function DeleteAccountDialog({
	open,
	onOpenChange,
}: DeleteAccountDialogProps) {
	const deleteAccount = useDeleteAccount();

	return (
		<ConfirmDialog
			open={open}
			onOpenChange={onOpenChange}
			title="Delete your account?"
			description="This deletes your account and the lists only you own. Lists you share with another owner stay with them. It can't be undone."
			confirmLabel="Delete account"
			pending={deleteAccount.isPending}
			error={deleteAccount.error}
			onConfirm={() => deleteAccount.mutate()}
		/>
	);
}

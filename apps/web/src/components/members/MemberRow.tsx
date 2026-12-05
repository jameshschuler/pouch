import { useState } from "react";
import { ConfirmDialog } from "#/components/shared/ConfirmDialog";
import { Button } from "#/components/ui/button";
import { useRemoveMember } from "#/hooks/useRemoveMember";
import type { Member } from "#/types/api";
import { memberRoleLabels } from "./member-roles";
import { NameForm } from "./NameForm";

interface MemberRowProps {
	member: Member;
	slug: string;
	canRemove: boolean;
}

export function MemberRow({ member, slug, canRemove }: MemberRowProps) {
	const [editing, setEditing] = useState(false);
	const removeMember = useRemoveMember(slug);
	const name = member.name ?? "No name yet";

	return (
		<li className="flex flex-col gap-2 py-2">
			<div className="flex min-w-0 items-center gap-3">
				<div className="flex min-w-0 flex-1 flex-col">
					<p className="truncate text-base font-medium">
						{name}
						{member.you && (
							<span className="font-normal text-muted-foreground"> (you)</span>
						)}
					</p>
					<p className="text-sm text-muted-foreground">
						{memberRoleLabels[member.role]}
					</p>
				</div>
				{member.you && !editing && (
					<Button variant="ghost" size="sm" onClick={() => setEditing(true)}>
						{member.name ? "Edit name" : "Add name"}
					</Button>
				)}
				{canRemove && !member.you && (
					<ConfirmDialog
						trigger={
							<Button variant="ghost" size="sm">
								Remove
							</Button>
						}
						title={`Remove ${name}?`}
						description="They lose access unless they open the collaborator link again, so reset it to stop that. Items they added stay."
						confirmLabel="Remove"
						pending={removeMember.isPending}
						error={removeMember.error}
						onConfirm={() => removeMember.mutate(member.userId)}
					/>
				)}
			</div>
			{editing && (
				<NameForm name={member.name} onSaved={() => setEditing(false)} />
			)}
		</li>
	);
}

import { Share2Icon } from "lucide-react";
import { useState } from "react";
import { MemberList } from "#/components/members/MemberList";
import { LinkField } from "#/components/shared/LinkField";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "#/components/ui/dialog";
import { Label } from "#/components/ui/label";
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "#/components/ui/select";
import { listLinkUrl } from "#/lib/edit-links";
import { shareLinkUrl } from "#/lib/share";
import type { List } from "#/types/api";
import { ResetLinkButton } from "./ResetLinkButton";

type Access = "view" | "collaborate";

const accessOptions: { value: Access; label: string }[] = [
	{ value: "view", label: "Viewer" },
	{ value: "collaborate", label: "Collaborator" },
];

export function ShareDialog({ list }: { list: List }) {
	const [access, setAccess] = useState<Access>("view");
	const origin = window.location.origin;
	const url =
		access === "collaborate" && list.collaboratorToken
			? listLinkUrl("collaborator", origin, list.collaboratorToken)
			: shareLinkUrl(origin, list.shareSlug);

	return (
		<Dialog>
			<DialogTrigger render={<Button variant="outline" />}>
				<Share2Icon data-icon="inline-start" />
				Share
			</DialogTrigger>
			<DialogContent className="sm:max-w-md">
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">Share</DialogTitle>
				</DialogHeader>
				{list.collaboratorToken && (
					<div className="flex flex-col gap-2">
						<Label id="share-access">Share as</Label>
						<Select
							items={accessOptions}
							value={access}
							onValueChange={(value) => setAccess(value ?? "view")}
						>
							<SelectTrigger aria-labelledby="share-access" className="w-full">
								<SelectValue />
							</SelectTrigger>
							<SelectContent>
								{accessOptions.map((option) => (
									<SelectItem key={option.value} value={option.value}>
										{option.label}
									</SelectItem>
								))}
							</SelectContent>
						</Select>
					</div>
				)}
				<div className="flex flex-col gap-1">
					<LinkField label="Share link" url={url} />
					{list.role === "owner" && (
						<ResetLinkButton
							slug={list.shareSlug}
							link={access === "collaborate" ? "collaborator" : "share"}
						/>
					)}
				</div>
				{list.members.length > 1 && <MemberList list={list} />}
			</DialogContent>
		</Dialog>
	);
}

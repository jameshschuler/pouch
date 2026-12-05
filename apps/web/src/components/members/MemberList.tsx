import { canRemoveMember } from "#/lib/members";
import type { List } from "#/types/api";
import { MemberRow } from "./MemberRow";

export function MemberList({ list }: { list: List }) {
	return (
		<section className="flex flex-col gap-1">
			<h3 className="text-sm font-medium text-muted-foreground">Shared with</h3>
			<ul className="flex flex-col divide-y divide-border">
				{list.members.map((member) => (
					<MemberRow
						key={member.userId}
						member={member}
						slug={list.shareSlug}
						canRemove={canRemoveMember(list.role, member)}
					/>
				))}
			</ul>
		</section>
	);
}

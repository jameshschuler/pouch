import { SaveEditLink } from "#/components/edit-links/SaveEditLink";
import { AddItemDialog } from "#/components/items/AddItemDialog";
import { Notice } from "#/components/shared/Notice";
import { ListGate } from "./ListGate";

export function ListDetail({ listId }: { listId: string }) {
	return (
		<ListGate listId={listId}>
			{(list) => (
				<section className="flex flex-col gap-4">
					<div className="flex min-w-0 items-center justify-between gap-3">
						<h1 className="min-w-0 truncate text-lg font-semibold">
							{list.title}
						</h1>
						<AddItemDialog listTitle={list.title} />
					</div>
					<SaveEditLink listId={list.id} editToken={list.editToken} />
					<Notice
						title="No items yet"
						description="Add the first thing you'd like. Books come with their cover and author from Open Library."
					/>
				</section>
			)}
		</ListGate>
	);
}

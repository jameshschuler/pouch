import { createFileRoute } from "@tanstack/react-router";
import { ListDetail } from "#/components/lists/ListDetail";

export const Route = createFileRoute("/lists/$listId")({
	component: ListPage,
});

function ListPage() {
	const { listId } = Route.useParams();
	return <ListDetail listId={listId} />;
}

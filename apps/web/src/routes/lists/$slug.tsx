import { createFileRoute } from "@tanstack/react-router";
import { ListDetail } from "#/components/lists/ListDetail";

export const Route = createFileRoute("/lists/$slug")({
	component: ListPage,
});

function ListPage() {
	const { slug } = Route.useParams();
	return <ListDetail slug={slug} />;
}

import { createFileRoute } from "@tanstack/react-router";
import { NewListForm } from "#/components/lists/NewListForm";

export const Route = createFileRoute("/lists/new")({
	head: () => ({ meta: [{ title: "New list · Pouch" }] }),
	component: NewList,
});

function NewList() {
	return (
		<section className="flex max-w-md flex-col gap-4">
			<h1 className="text-lg font-semibold">New list</h1>
			<NewListForm />
		</section>
	);
}

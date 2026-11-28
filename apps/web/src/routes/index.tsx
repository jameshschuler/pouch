import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/")({ component: Home });

function Home() {
	return (
		<main className="mx-auto flex max-w-2xl flex-col gap-3 p-6">
			<h1 className="text-xl font-medium">Pouch</h1>
			<p className="text-sm text-muted-foreground">
				Bookshelves and book wishlists. Nothing here yet.
			</p>
		</main>
	);
}

import { createFileRoute } from "@tanstack/react-router";
import { HomePage } from "#/components/home/HomePage";

const description =
	"Make a wishlist for a birthday, Christmas or a baby shower, and share it with one link.";

export const Route = createFileRoute("/")({
	head: () => ({
		meta: [
			{ title: "Pouch" },
			{ name: "description", content: description },
			{ property: "og:title", content: "Pouch" },
			{ property: "og:description", content: description },
			{ property: "og:type", content: "website" },
		],
	}),
	component: HomePage,
});

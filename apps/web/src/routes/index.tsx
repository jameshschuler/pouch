import { createFileRoute } from "@tanstack/react-router";
import { YourLists } from "#/components/lists/YourLists";

export const Route = createFileRoute("/")({ component: YourLists });

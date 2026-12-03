import { createFileRoute } from "@tanstack/react-router";
import { LoginPage } from "#/components/account/LoginPage";

export const Route = createFileRoute("/login")({
	component: LoginPage,
});

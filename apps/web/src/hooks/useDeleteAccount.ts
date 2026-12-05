import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useRef } from "react";
import { api } from "#/lib/api";
import { startFresh } from "#/lib/supabase";

export function useDeleteAccount() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();
	const deleted = useRef(false);

	return useMutation({
		mutationFn: async () => {
			if (!deleted.current) {
				await api<void>("/me", { method: "DELETE" });
				deleted.current = true;
			}
			await startFresh();
		},
		onSuccess: async () => {
			await navigate({ to: "/" });
			await queryClient.resetQueries();
		},
	});
}

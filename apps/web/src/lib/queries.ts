import { queryOptions } from "@tanstack/react-query";
import type { Me } from "#/types/api";
import { api } from "./api";

export const meQuery = queryOptions({
	queryKey: ["me"],
	queryFn: () => api<Me>("/me"),
});

import { createContext, useContext } from "react";

export type Names = Record<string, string>;

const NamesContext = createContext<Names>({});

interface NamesProviderProps {
	names: Names;
	children: React.ReactNode;
}

export function NamesProvider({ names, children }: NamesProviderProps) {
	return (
		<NamesContext.Provider value={names}>{children}</NamesContext.Provider>
	);
}

export function useNamesContext(): Names {
	return useContext(NamesContext);
}

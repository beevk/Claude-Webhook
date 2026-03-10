import { createContext, useContext } from 'react';

export const AltKeyContext = createContext(false);

export function useAltKey(): boolean {
  return useContext(AltKeyContext);
}

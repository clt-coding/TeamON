import { createContext } from "react";

export type MockUser = {
  email: string;
  username: string;
  discordTag: string;
  age: number;
  country: string;
  languages: string[];
  position: string;
  rank?: string;
};

export type MockAuthContextType = {
  user: MockUser | null;
  registerUser: (user: MockUser) => void;
};

export const MockAuthContext =
  createContext<MockAuthContextType | undefined>(undefined);
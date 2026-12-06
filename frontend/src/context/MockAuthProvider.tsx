import { useState, type ReactNode } from "react";
import {
  MockAuthContext,
  type MockUser,
} from "./mockAuthContext";

export function MockAuthProvider({
  children,
}: {
  children: ReactNode;
}) {
  const [user, setUser] = useState<MockUser | null>(null);

  const registerUser = (newUser: MockUser) => {
    setUser(newUser);
  };

  return (
    <MockAuthContext.Provider value={{ user, registerUser }}>
      {children}
    </MockAuthContext.Provider>
  );
}
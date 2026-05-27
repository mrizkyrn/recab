import { type ReactNode, useEffect, useRef } from 'react';
import { AuthContext } from '../contexts/auth-context';
import { useCurrentUser, useLogout } from '../hooks/auth/auth-queries';

interface AuthProviderProps {
  children: ReactNode;
}

export function AuthProvider({ children }: AuthProviderProps) {
  const { data: user, isLoading } = useCurrentUser();
  const logoutMutation = useLogout();
  const isHandlingLogout = useRef(false);

  useEffect(() => {
    const handleUnauthorized = () => {
      if (isHandlingLogout.current || !user) {
        return;
      }

      console.log('Handling unauthorized event');
      isHandlingLogout.current = true;

      logoutMutation.mutate(undefined, {
        onSettled: () => {
          isHandlingLogout.current = false;
        },
      });
    };

    window.addEventListener('unauthorized', handleUnauthorized);
    return () => {
      window.removeEventListener('unauthorized', handleUnauthorized);
    };
  }, [logoutMutation, user]);

  const contextValue = {
    user: user || null,
    isLoading,
    isAuthenticated: !!user,
  };

  return <AuthContext.Provider value={contextValue}>{children}</AuthContext.Provider>;
}

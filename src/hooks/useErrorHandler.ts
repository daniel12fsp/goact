import { useState, useCallback } from 'react';

export interface ErrorHandlerState {
  error: string | null;
  handleError: (err: Error | string) => void;
  clearError: () => void;
}

export function useErrorHandler(): ErrorHandlerState {
  const [error, setError] = useState<string | null>(null);

  const handleError = useCallback((err: Error | string) => {
    const message = err instanceof Error ? err.message : err;
    setError(message);
    console.error('Error:', message);
  }, []);

  const clearError = useCallback(() => {
    setError(null);
  }, []);

  return { error, handleError, clearError };
}

export default useErrorHandler;

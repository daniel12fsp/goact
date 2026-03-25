import { Component, ReactNode } from 'react';

export interface ModuleProps<T = unknown> {
  data: T;
  className?: string;
  refreshInterval?: number;
  fallback?: ReactNode;
  onError?: (error: Error) => void;
  children: ReactNode;
}

interface ModuleState {
  hasError: boolean;
  error: Error | null;
}

class Module<T = unknown> extends Component<ModuleProps<T>, ModuleState> {
  public state: ModuleState = {
    hasError: false,
    error: null,
  };

  public static getDerivedStateFromError(error: Error): ModuleState {
    return { hasError: true, error };
  }

  public componentDidCatch(error: Error, errorInfo: { componentStack: string }) {
    console.error('Module error:', error, errorInfo);
    this.props.onError?.(error);
  }

  public render() {
    if (this.state.hasError) {
      return (
        this.props.fallback || (
          <div className="module-error" title={this.state.error?.message}>
            !
          </div>
        )
      );
    }

    return <div className={this.props.className}>{this.props.children}</div>;
  }
}

export default Module;

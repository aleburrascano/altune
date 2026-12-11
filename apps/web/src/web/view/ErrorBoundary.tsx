import { strings } from '@generated/strings';
import type { Telemetry } from '@shared/telemetry';
import { useTelemetry } from '@shared/telemetry';
import type { ReactNode } from 'react';
import { Component } from 'react';

interface CatcherProps {
  reportClientError: Telemetry['reportClientError'];
  children: ReactNode;
}

interface CatcherState {
  failed: boolean;
}

class Catcher extends Component<CatcherProps, CatcherState> {
  override state: CatcherState = { failed: false };

  static getDerivedStateFromError(): CatcherState {
    return { failed: true };
  }

  override componentDidCatch(error: unknown): void {
    this.props.reportClientError(error, 'boundary');
  }

  override render(): ReactNode {
    if (!this.state.failed) return this.props.children;
    return (
      <section role="alert" className="grid gap-2 p-4">
        <h1>Something went wrong</h1>
        <p>The page hit a problem. Your changes on the server are safe.</p>
        <div>
          <button
            type="button"
            className="button"
            onClick={() => {
              this.setState({ failed: false });
            }}
          >
            {strings.common.retry.action}
          </button>
        </div>
      </section>
    );
  }
}

interface ErrorBoundaryProps {
  children: ReactNode;
}

export function ErrorBoundary({ children }: ErrorBoundaryProps) {
  const { reportClientError } = useTelemetry();
  return <Catcher reportClientError={reportClientError}>{children}</Catcher>;
}

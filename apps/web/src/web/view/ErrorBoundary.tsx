import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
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
        <h1>{strings.app.boundary.title}</h1>
        <p>{strings.app.boundary.body}</p>
        <div>
          <ActionButton
            action="app-shell.boundary.retry"
            className="button"
            onAct={() => {
              this.setState({ failed: false });
            }}
          >
            {strings.common.retry.action}
          </ActionButton>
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

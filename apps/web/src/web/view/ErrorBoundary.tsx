import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import type { Telemetry } from '@shared/telemetry';
import { useTelemetry } from '@shared/telemetry';
import type { ReactNode } from 'react';
import { Component } from 'react';

const MARK_PX = 24;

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
      <main className="center-page">
        <div role="alert" className="center-body">
          <span className="auth-mark bad">
            <Icon name="errorCircle" size={MARK_PX} />
          </span>
          <h1>{strings.app.boundary.title}</h1>
          <p className="muted">{strings.app.boundary.body}</p>
        </div>
        <ActionButton
          action="app-shell.boundary.retry"
          className="btn btn-primary"
          onAct={() => {
            this.setState({ failed: false });
          }}
        >
          <Icon name="retry" />
          {strings.common.retry.action}
        </ActionButton>
      </main>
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

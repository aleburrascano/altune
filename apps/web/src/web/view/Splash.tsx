import { strings } from '@generated/strings';
import { Icon } from '@shared/icons';

const SPINNER_PX = 16;

export function Splash() {
  return (
    <main className="center-page" aria-busy="true">
      <p className="auth-wordmark-dark">{strings.app.frame.brand.title}</p>
      <p role="status" className="loading">
        <span className="spin">
          <Icon name="retry" size={SPINNER_PX} />
        </span>
        {strings.app.splash.status}
      </p>
    </main>
  );
}

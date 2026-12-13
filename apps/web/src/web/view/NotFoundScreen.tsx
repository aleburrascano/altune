import { strings } from '@generated/strings';
import { ActionLink } from '@shared/actions';
import { Icon } from '@shared/icons';

export function NotFoundScreen() {
  return (
    <section aria-labelledby="not-found-title" className="empty">
      <span className="muted">
        <Icon name="notFound" size={32} />
      </span>
      <h1 id="not-found-title">{strings.app.notFound.title}</h1>
      <p>{strings.app.notFound.body}</p>
      <ActionLink action="app-shell.not-found.go-home" to="/" className="btn btn-primary">
        {strings.app.notFound.home.action}
      </ActionLink>
    </section>
  );
}

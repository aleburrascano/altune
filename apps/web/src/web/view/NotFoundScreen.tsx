import { strings } from '@generated/strings';
import { ActionLink } from '@shared/actions';

export function NotFoundScreen() {
  return (
    <section aria-labelledby="not-found-title" className="grid gap-2">
      <h1 id="not-found-title">{strings.app.notFound.title}</h1>
      <p>
        {strings.app.notFound.body}{' '}
        <ActionLink action="app-shell.not-found.go-home" to="/" className="underline">
          {strings.app.notFound.home.action}
        </ActionLink>
      </p>
    </section>
  );
}

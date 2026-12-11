import { strings } from '@generated/strings';
import { Link } from 'react-router-dom';

export function NotFoundScreen() {
  return (
    <section aria-labelledby="not-found-title" className="grid gap-2">
      <h1 id="not-found-title">{strings.app.notFound.title}</h1>
      <p>
        {strings.app.notFound.body}{' '}
        <Link to="/" className="underline">
          {strings.app.notFound.home.action}
        </Link>
      </p>
    </section>
  );
}
